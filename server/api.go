package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"
)

const (
	maxUploadMemory = 10 << 20 // 10 MB for multipart parsing
)

var allowedImageTypes = map[string]string{
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
}

// InitAPI registers all API routes.
func (p *Plugin) InitAPI() {
	r := mux.NewRouter()
	apiRouter := r.PathPrefix("/api/v1").Subrouter()

	apiRouter.HandleFunc("/packs", p.handleGetPacks).Methods(http.MethodGet)
	apiRouter.HandleFunc("/packs", p.handleCreatePack).Methods(http.MethodPost)
	apiRouter.HandleFunc("/packs/{packId}", p.handleDeletePack).Methods(http.MethodDelete)
	apiRouter.HandleFunc("/packs/{packId}/stickers", p.handleGetPackStickers).Methods(http.MethodGet)
	apiRouter.HandleFunc("/packs/{packId}/stickers", p.handleUploadSticker).Methods(http.MethodPost)
	apiRouter.HandleFunc("/stickers/{stickerId}", p.handleDeleteSticker).Methods(http.MethodDelete)
	apiRouter.HandleFunc("/stickers/{stickerId}/send", p.handleSendSticker).Methods(http.MethodPost)
	apiRouter.HandleFunc("/stickers/{stickerId}/image", p.handleGetStickerImage).Methods(http.MethodGet)
	apiRouter.HandleFunc("/stickers/{stickerId}/sound", p.handleGetStickerSound).Methods(http.MethodGet)
	apiRouter.HandleFunc("/packs/import", p.handleImportPack).Methods(http.MethodPost)
	apiRouter.HandleFunc("/recent", p.handleGetRecent).Methods(http.MethodGet)

	p.router = r
}

// getUserID extracts and validates the user ID from the request.
func (p *Plugin) getUserID(r *http.Request) string {
	return r.Header.Get("Mattermost-User-Id")
}

// isAdmin checks if the user has system admin role.
func (p *Plugin) isAdmin(userID string) bool {
	user, appErr := p.API.GetUser(userID)
	if appErr != nil {
		return false
	}
	return user.IsSystemAdmin()
}

// canAccessPack checks if a user can access a pack (global, creator, or admin).
func (p *Plugin) canAccessPack(userID, packID string) bool {
	pack, err := p.store.GetStickerPack(packID)
	if err != nil || pack == nil {
		return false
	}
	if pack.IsGlobal {
		return true
	}
	if pack.CreatorID == userID {
		return true
	}
	return p.isAdmin(userID)
}

// getConfiguration loads the plugin configuration.
func (p *Plugin) getConfiguration() *Configuration {
	cfg := &Configuration{
		MaxStickerSizeKB:   512,
		MaxStickersPerPack: 50,
		AllowUserPacks:     true,
	}
	if err := p.API.LoadPluginConfiguration(cfg); err != nil {
		p.API.LogError("Failed to load plugin configuration", "error", err.Error())
	}
	return cfg
}

func writeJSON(w http.ResponseWriter, statusCode int, v interface{}) {
	data, err := json.Marshal(v)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_, _ = w.Write(data)
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, map[string]string{"error": message})
}

// GET /api/v1/packs
func (p *Plugin) handleGetPacks(w http.ResponseWriter, r *http.Request) {
	userID := p.getUserID(r)
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	var packs []*StickerPack

	// Global packs
	globalIDs, err := p.store.GetGlobalPackIDs()
	if err != nil {
		p.API.LogError("Failed to get global packs", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to get global packs")
		return
	}
	for _, id := range globalIDs {
		pack, err := p.store.GetStickerPack(id)
		if err != nil {
			p.API.LogError("Failed to get pack", "packId", id, "error", err.Error())
			continue
		}
		if pack != nil {
			packs = append(packs, pack)
		}
	}

	// User packs
	userIDs, err := p.store.GetUserPackIDs(userID)
	if err != nil {
		p.API.LogError("Failed to get user packs", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to get user packs")
		return
	}
	for _, id := range userIDs {
		pack, err := p.store.GetStickerPack(id)
		if err != nil {
			p.API.LogError("Failed to get pack", "packId", id, "error", err.Error())
			continue
		}
		if pack != nil {
			packs = append(packs, pack)
		}
	}

	if packs == nil {
		packs = make([]*StickerPack, 0)
	}

	writeJSON(w, http.StatusOK, packs)
}

// POST /api/v1/packs
func (p *Plugin) handleCreatePack(w http.ResponseWriter, r *http.Request) {
	userID := p.getUserID(r)
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB limit

	var req struct {
		Name     string `json:"name"`
		IsGlobal bool   `json:"is_global"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, "pack name is required")
		return
	}

	if len(req.Name) > 100 {
		writeError(w, http.StatusBadRequest, "pack name too long (max 100 characters)")
		return
	}

	if req.IsGlobal && !p.isAdmin(userID) {
		writeError(w, http.StatusForbidden, "only admins can create global packs")
		return
	}

	cfg := p.getConfiguration()
	if !req.IsGlobal && !cfg.AllowUserPacks && !p.isAdmin(userID) {
		writeError(w, http.StatusForbidden, "user packs are not allowed")
		return
	}

	if !req.IsGlobal {
		userPacks, _ := p.store.GetUserPackIDs(userID)
		if len(userPacks) >= 50 {
			writeError(w, http.StatusBadRequest, "maximum number of packs reached (50)")
			return
		}
	}

	pack := &StickerPack{
		ID:        model.NewId(),
		Name:      strings.TrimSpace(req.Name),
		IsGlobal:  req.IsGlobal,
		CreatorID: userID,
		CreateAt:  model.GetMillis(),
	}

	if err := p.store.SaveStickerPack(pack); err != nil {
		p.API.LogError("Failed to save pack", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to create pack")
		return
	}

	if pack.IsGlobal {
		if err := p.store.AddGlobalPack(pack.ID); err != nil {
			p.API.LogError("Failed to add global pack", "error", err.Error())
			writeError(w, http.StatusInternalServerError, "failed to register global pack")
			return
		}
	} else {
		if err := p.store.AddUserPack(userID, pack.ID); err != nil {
			p.API.LogError("Failed to add user pack", "error", err.Error())
			writeError(w, http.StatusInternalServerError, "failed to register user pack")
			return
		}
	}

	writeJSON(w, http.StatusCreated, pack)
}

// DELETE /api/v1/packs/{packId}
func (p *Plugin) handleDeletePack(w http.ResponseWriter, r *http.Request) {
	userID := p.getUserID(r)
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	packID := mux.Vars(r)["packId"]

	pack, err := p.store.GetStickerPack(packID)
	if err != nil {
		p.API.LogError("Failed to get pack", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to get pack")
		return
	}
	if pack == nil {
		writeError(w, http.StatusNotFound, "pack not found")
		return
	}

	if pack.CreatorID != userID && !p.isAdmin(userID) {
		writeError(w, http.StatusForbidden, "not authorized to delete this pack")
		return
	}

	// Delete all stickers in the pack (including file and sound data)
	stickerIDs, err := p.store.GetPackStickerIDs(packID)
	if err != nil {
		p.API.LogError("Failed to get pack sticker IDs", "error", err.Error())
	}
	for _, sID := range stickerIDs {
		p.deleteChunkedData("file:" + sID)
		p.deleteChunkedData("sound:" + sID)
		if err := p.store.DeleteSticker(sID); err != nil {
			p.API.LogError("Failed to delete sticker during pack deletion", "stickerId", sID, "error", err.Error())
		}
	}

	// Remove from global or user list
	if pack.IsGlobal {
		_ = p.store.RemoveGlobalPack(packID)
	} else {
		_ = p.store.RemoveUserPack(pack.CreatorID, packID)
	}

	if err := p.store.DeleteStickerPack(packID); err != nil {
		p.API.LogError("Failed to delete pack", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to delete pack")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// GET /api/v1/packs/{packId}/stickers
func (p *Plugin) handleGetPackStickers(w http.ResponseWriter, r *http.Request) {
	userID := p.getUserID(r)
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	packID := mux.Vars(r)["packId"]

	if !p.canAccessPack(userID, packID) {
		writeError(w, http.StatusForbidden, "not authorized to access this pack")
		return
	}

	stickers, err := p.store.GetPackStickers(packID)
	if err != nil {
		p.API.LogError("Failed to get pack stickers", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to get stickers")
		return
	}

	if stickers == nil {
		stickers = []Sticker{}
	}

	writeJSON(w, http.StatusOK, stickers)
}

// POST /api/v1/packs/{packId}/stickers
func (p *Plugin) handleUploadSticker(w http.ResponseWriter, r *http.Request) {
	userID := p.getUserID(r)
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	packID := mux.Vars(r)["packId"]

	pack, err := p.store.GetStickerPack(packID)
	if err != nil {
		p.API.LogError("Failed to get pack", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to get pack")
		return
	}
	if pack == nil {
		writeError(w, http.StatusNotFound, "pack not found")
		return
	}

	if pack.CreatorID != userID && !p.isAdmin(userID) {
		writeError(w, http.StatusForbidden, "not authorized to add stickers to this pack")
		return
	}

	cfg := p.getConfiguration()

	// Check sticker count limit
	existingIDs, err := p.store.GetPackStickerIDs(packID)
	if err != nil {
		p.API.LogError("Failed to get pack sticker IDs", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to check sticker count")
		return
	}
	if len(existingIDs) >= cfg.MaxStickersPerPack {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("pack already has maximum of %d stickers", cfg.MaxStickersPerPack))
		return
	}

	if err := r.ParseMultipartForm(maxUploadMemory); err != nil {
		writeError(w, http.StatusBadRequest, "failed to parse multipart form")
		return
	}

	file, header, err := r.FormFile("sticker")
	if err != nil {
		writeError(w, http.StatusBadRequest, "sticker file is required")
		return
	}
	defer file.Close()

	// Validate file type by extension
	ext := strings.ToLower(filepath.Ext(header.Filename))
	contentType, ok := allowedImageTypes[ext]
	if !ok {
		writeError(w, http.StatusBadRequest, "unsupported image format (allowed: png, gif, webp, jpg)")
		return
	}

	// Read file content with size limit
	maxBytes := int64(cfg.MaxStickerSizeKB) * 1024
	limitedReader := io.LimitReader(file, maxBytes+1)
	fileData, err := io.ReadAll(limitedReader)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read file")
		return
	}
	if int64(len(fileData)) > maxBytes {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("file too large (max %d KB)", cfg.MaxStickerSizeKB))
		return
	}

	// Validate file content type by magic bytes
	detectedType := http.DetectContentType(fileData)
	allowedMIME := map[string]bool{
		"image/png": true, "image/gif": true, "image/webp": true, "image/jpeg": true,
	}
	if !allowedMIME[detectedType] {
		writeError(w, http.StatusBadRequest, "file content is not a supported image type")
		return
	}

	// Parse image dimensions
	imgCfg, _, err := image.DecodeConfig(bytes.NewReader(fileData))
	if err != nil {
		p.API.LogWarn("Failed to decode image config", "error", err.Error())
		// Non-fatal: webp might not decode; set 0 dimensions
	}

	// Determine sticker name from filename
	stickerName := strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename))
	if formName := r.FormValue("name"); formName != "" {
		stickerName = formName
	}

	if len(stickerName) > 100 {
		writeError(w, http.StatusBadRequest, "sticker name too long (max 100 characters)")
		return
	}

	stickerID := model.NewId()

	// Store file data using chunked storage for large file support
	fileKey := "file:" + stickerID
	if storeErr := p.storeChunkedData(fileKey, fileData); storeErr != nil {
		p.API.LogError("Failed to store file data", "error", storeErr.Error())
		writeError(w, http.StatusInternalServerError, "failed to upload sticker file")
		return
	}
	_ = contentType // used for validation

	sticker := &Sticker{
		ID:        stickerID,
		PackID:    packID,
		Name:      stickerName,
		Extension: ext, // store the file extension for content-type detection
		Width:     imgCfg.Width,
		Height:    imgCfg.Height,
		CreatorID: userID,
		CreateAt:  model.GetMillis(),
	}

	if err := p.store.SaveSticker(sticker); err != nil {
		p.API.LogError("Failed to save sticker", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to save sticker")
		return
	}

	if err := p.store.AddStickerToPack(packID, sticker.ID); err != nil {
		p.API.LogError("Failed to add sticker to pack", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to add sticker to pack")
		return
	}

	// Set as cover if first sticker
	if pack.CoverID == "" {
		pack.CoverID = sticker.ID
		_ = p.store.SaveStickerPack(pack)
	}

	writeJSON(w, http.StatusCreated, sticker)
}

// DELETE /api/v1/stickers/{stickerId}
func (p *Plugin) handleDeleteSticker(w http.ResponseWriter, r *http.Request) {
	userID := p.getUserID(r)
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	stickerID := mux.Vars(r)["stickerId"]

	sticker, err := p.store.GetSticker(stickerID)
	if err != nil {
		p.API.LogError("Failed to get sticker", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to get sticker")
		return
	}
	if sticker == nil {
		writeError(w, http.StatusNotFound, "sticker not found")
		return
	}

	if sticker.CreatorID != userID && !p.isAdmin(userID) {
		writeError(w, http.StatusForbidden, "not authorized to delete this sticker")
		return
	}

	_ = p.store.RemoveStickerFromPack(sticker.PackID, stickerID)
	p.deleteChunkedData("file:" + stickerID)
	p.deleteChunkedData("sound:" + stickerID)

	if err := p.store.DeleteSticker(stickerID); err != nil {
		p.API.LogError("Failed to delete sticker", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to delete sticker")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// POST /api/v1/stickers/{stickerId}/send
func (p *Plugin) handleSendSticker(w http.ResponseWriter, r *http.Request) {
	userID := p.getUserID(r)
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	stickerID := mux.Vars(r)["stickerId"]

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1MB limit

	var req struct {
		ChannelID string `json:"channel_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.ChannelID == "" {
		writeError(w, http.StatusBadRequest, "channel_id is required")
		return
	}

	// Verify channel membership
	if _, appErr := p.API.GetChannelMember(req.ChannelID, userID); appErr != nil {
		writeError(w, http.StatusForbidden, "not a member of this channel")
		return
	}

	sticker, err := p.store.GetSticker(stickerID)
	if err != nil {
		p.API.LogError("Failed to get sticker", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to get sticker")
		return
	}
	if sticker == nil {
		writeError(w, http.StatusNotFound, "sticker not found")
		return
	}

	// Get pack name for metadata
	packName := ""
	pack, err := p.store.GetStickerPack(sticker.PackID)
	if err == nil && pack != nil {
		packName = pack.Name
	}

	post := &model.Post{
		UserId:    userID,
		ChannelId: req.ChannelID,
		Type:      "custom_sticker",
		Props: model.StringInterface{
			"sticker_id":   sticker.ID,
			"sticker_name": sticker.Name,
			"pack_name":    packName,
			"has_sound":    sticker.HasSound,
		},
	}

	createdPost, appErr := p.API.CreatePost(post)
	if appErr != nil {
		p.API.LogError("Failed to create post", "error", appErr.Error())
		writeError(w, http.StatusInternalServerError, "failed to send sticker")
		return
	}

	// Update recent stickers
	_ = p.store.AddRecentSticker(userID, stickerID)

	writeJSON(w, http.StatusCreated, createdPost)
}

// GET /api/v1/stickers/{stickerId}/image
func (p *Plugin) handleGetStickerImage(w http.ResponseWriter, r *http.Request) {
	userID := p.getUserID(r)
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	stickerID := mux.Vars(r)["stickerId"]

	sticker, err := p.store.GetSticker(stickerID)
	if err != nil {
		p.API.LogError("Failed to get sticker", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to get sticker")
		return
	}
	if sticker == nil {
		writeError(w, http.StatusNotFound, "sticker not found")
		return
	}

	fileKey := "file:" + stickerID
	fileData, loadErr := p.loadChunkedData(fileKey)
	if loadErr != nil {
		p.API.LogError("Failed to read file data", "error", loadErr.Error())
		writeError(w, http.StatusInternalServerError, "failed to read sticker image")
		return
	}
	if fileData == nil {
		writeError(w, http.StatusNotFound, "sticker image not found")
		return
	}

	// Extension stores the file extension (e.g. ".png")
	contentType, ok := allowedImageTypes[sticker.Extension]
	if !ok {
		contentType = "image/png"
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(fileData)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(fileData)
}

// GET /api/v1/stickers/{stickerId}/sound
func (p *Plugin) handleGetStickerSound(w http.ResponseWriter, r *http.Request) {
	userID := p.getUserID(r)
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	stickerID := mux.Vars(r)["stickerId"]

	soundKey := "sound:" + stickerID
	soundData, loadErr := p.loadChunkedData(soundKey)
	if loadErr != nil {
		p.API.LogError("Failed to read sound data", "error", loadErr.Error())
		writeError(w, http.StatusInternalServerError, "failed to read sticker sound")
		return
	}
	if soundData == nil {
		writeError(w, http.StatusNotFound, "sticker sound not found")
		return
	}

	w.Header().Set("Content-Type", "audio/mp4")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(soundData)))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(soundData)
}

// GET /api/v1/recent
func (p *Plugin) handleGetRecent(w http.ResponseWriter, r *http.Request) {
	userID := p.getUserID(r)
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	ids, err := p.store.GetRecentStickers(userID)
	if err != nil {
		p.API.LogError("Failed to get recent stickers", "error", err.Error())
		writeError(w, http.StatusInternalServerError, "failed to get recent stickers")
		return
	}

	stickers := make([]Sticker, 0, len(ids))
	for _, id := range ids {
		sticker, err := p.store.GetSticker(id)
		if err != nil {
			p.API.LogError("Failed to get sticker", "stickerId", id, "error", err.Error())
			continue
		}
		if sticker != nil {
			stickers = append(stickers, *sticker)
		}
	}

	writeJSON(w, http.StatusOK, stickers)
}
