package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/mattermost/mattermost/server/public/model"
)

const maxReadZipFileSize = 5 << 20 // 5MB per file within ZIP

const (
	maxZipUploadSize     = 50 << 20 // 50 MB
	maxLineFileSizeBytes = 2 << 20  // 2 MB per individual file within the ZIP
)

// POST /api/v1/packs/import
func (p *Plugin) handleImportPack(w http.ResponseWriter, r *http.Request) {
	userID := p.getUserID(r)
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "not authenticated")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 50<<20) // 50MB limit for ZIP

	if err := r.ParseMultipartForm(maxZipUploadSize); err != nil {
		writeError(w, http.StatusBadRequest, "failed to parse multipart form")
		return
	}

	isGlobal := r.FormValue("is_global") == "true"
	if isGlobal && !p.isAdmin(userID) {
		writeError(w, http.StatusForbidden, "only admins can create global packs")
		return
	}

	cfg := p.getConfiguration()
	if !isGlobal && !cfg.AllowUserPacks && !p.isAdmin(userID) {
		writeError(w, http.StatusForbidden, "user packs are not allowed")
		return
	}

	file, header, err := r.FormFile("zip")
	if err != nil {
		writeError(w, http.StatusBadRequest, "zip file is required")
		return
	}
	defer file.Close()

	if header.Size > maxZipUploadSize {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("zip file too large (max %d MB)", maxZipUploadSize>>20))
		return
	}

	zipData, err := io.ReadAll(file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read zip file")
		return
	}

	zipReader, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid zip file")
		return
	}

	// Build a map of filename -> *zip.File for quick lookup (with Zip Slip protection)
	fileMap := make(map[string]*zip.File)
	for _, f := range zipReader.File {
		cleanName := filepath.ToSlash(f.Name)
		if strings.Contains(cleanName, "..") {
			continue
		}
		fileMap[cleanName] = f
	}

	// Find and parse productInfo.meta
	metaFile, ok := fileMap["productInfo.meta"]
	if !ok {
		writeError(w, http.StatusBadRequest, "productInfo.meta not found in zip")
		return
	}

	productInfo, err := parseProductInfo(metaFile)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("failed to parse productInfo.meta: %v", err))
		return
	}

	// Determine pack name: prefer zh_TW > en > first available
	packName := getPackName(productInfo)
	if packName == "" {
		packName = "Line Sticker Pack"
	}

	pack := &StickerPack{
		ID:        model.NewId(),
		Name:      packName,
		IsGlobal:  isGlobal,
		CreatorID: userID,
		CreateAt:  model.GetMillis(),
		HasSound:  productInfo.HasSound,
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

	stickers := make([]Sticker, 0, len(productInfo.Stickers))

	for i, stickerInfo := range productInfo.Stickers {
		idStr := strconv.Itoa(stickerInfo.ID)
		stickerID := model.NewId()

		// Try to read animation file first, then fallback to root-level static image
		animData, animErr := readZipFile(fileMap, "animation/"+idStr+".png")
		if animErr != nil {
			// Fallback to root-level static PNG
			animData, animErr = readZipFile(fileMap, idStr+".png")
			if animErr != nil {
				p.API.LogWarn("Skipping sticker: no image found", "lineId", idStr)
				continue
			}
		}

		// Line import uses a generous 2MB per-file limit (not MaxStickerSizeKB)
		if int64(len(animData)) > maxLineFileSizeBytes {
			p.API.LogWarn("Skipping sticker: file too large", "lineId", idStr, "size", len(animData))
			continue
		}

		// Store animation/image data using chunked storage to avoid KV size limits
		if err := p.storeChunkedData("file:"+stickerID, animData); err != nil {
			p.API.LogError("Failed to store sticker file", "lineId", idStr, "error", err.Error())
			continue
		}

		hasSound := false
		// Try to read sound file
		if productInfo.HasSound {
			soundData, soundErr := readZipFile(fileMap, "sound/"+idStr+".m4a")
			if soundErr == nil && len(soundData) > 0 {
				if err := p.storeChunkedData("sound:"+stickerID, soundData); err != nil {
					p.API.LogError("Failed to store sound file", "lineId", idStr, "error", err.Error())
				} else {
					hasSound = true
				}
			}
		}

		sticker := Sticker{
			ID:        stickerID,
			PackID:    pack.ID,
			Name:      fmt.Sprintf("%s #%d", packName, i+1),
			Extension: ".png",
			Width:     stickerInfo.Width,
			Height:    stickerInfo.Height,
			CreatorID: userID,
			CreateAt:  model.GetMillis(),
			HasSound:  hasSound,
		}

		if err := p.store.SaveSticker(&sticker); err != nil {
			p.API.LogError("Failed to save sticker", "lineId", idStr, "error", err.Error())
			continue
		}

		if err := p.store.AddStickerToPack(pack.ID, sticker.ID); err != nil {
			p.API.LogError("Failed to add sticker to pack", "lineId", idStr, "error", err.Error())
			continue
		}

		// Set first sticker as cover
		if i == 0 {
			pack.CoverID = sticker.ID
			_ = p.store.SaveStickerPack(pack)
		}

		stickers = append(stickers, sticker)
	}

	pack.Stickers = stickers
	writeJSON(w, http.StatusCreated, pack)
}

func parseProductInfo(f *zip.File) (*LineProductInfo, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open productInfo.meta: %w", err)
	}
	defer rc.Close()

	data, err := io.ReadAll(rc)
	if err != nil {
		return nil, fmt.Errorf("failed to read productInfo.meta: %w", err)
	}

	var info LineProductInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	return &info, nil
}

func getPackName(info *LineProductInfo) string {
	if name, ok := info.Title["zh_TW"]; ok && name != "" {
		return name
	}
	if name, ok := info.Title["en"]; ok && name != "" {
		return name
	}
	// Return first available title
	for _, name := range info.Title {
		if name != "" {
			return name
		}
	}
	return ""
}

// kvChunkSize is the max bytes per KV value. Mattermost KV store may limit
// individual values (commonly ~64KB depending on deployment). We use 60KB
// chunks to stay safely under any limit while minimising chunk count.
const kvChunkSize = 60 * 1024 // 60 KB

// storeChunkedData stores data that may exceed the KV per-value limit by
// splitting it into chunks: key:chunk:0, key:chunk:1, ... and storing the
// total length in key:meta.  If the data fits in a single chunk it is stored
// directly under the original key for backward compatibility.
func (p *Plugin) storeChunkedData(key string, data []byte) error {
	if len(data) <= kvChunkSize {
		// Small enough — store directly (backward compatible with existing stickers).
		if kvErr := p.API.KVSet(key, data); kvErr != nil {
			return fmt.Errorf("KVSet %s: %s", key, kvErr.Error())
		}
		return nil
	}

	// Store metadata: total size so we know how many chunks to read.
	meta := fmt.Sprintf(`{"size":%d,"chunk_size":%d}`, len(data), kvChunkSize)
	if kvErr := p.API.KVSet(key+":meta", []byte(meta)); kvErr != nil {
		return fmt.Errorf("KVSet meta %s: %s", key, kvErr.Error())
	}

	for i := 0; i*kvChunkSize < len(data); i++ {
		start := i * kvChunkSize
		end := start + kvChunkSize
		if end > len(data) {
			end = len(data)
		}
		chunkKey := fmt.Sprintf("%s:chunk:%d", key, i)
		if kvErr := p.API.KVSet(chunkKey, data[start:end]); kvErr != nil {
			return fmt.Errorf("KVSet chunk %s: %s", chunkKey, kvErr.Error())
		}
	}
	return nil
}

// loadChunkedData reads data that was stored by storeChunkedData. It first
// checks for a :meta key; if absent, it falls back to reading the key
// directly (backward compatible with old non-chunked data).
func (p *Plugin) loadChunkedData(key string) ([]byte, error) {
	metaData, metaErr := p.API.KVGet(key + ":meta")
	if metaErr != nil {
		return nil, fmt.Errorf("KVGet meta %s: %s", key, metaErr.Error())
	}

	if metaData == nil {
		// No meta → stored as a single value (backward compatible).
		data, kvErr := p.API.KVGet(key)
		if kvErr != nil {
			return nil, fmt.Errorf("KVGet %s: %s", key, kvErr.Error())
		}
		return data, nil
	}

	// Parse meta to get size and chunk_size.
	var meta struct {
		Size      int `json:"size"`
		ChunkSize int `json:"chunk_size"`
	}
	if err := json.Unmarshal(metaData, &meta); err != nil {
		return nil, fmt.Errorf("unmarshal meta %s: %w", key, err)
	}

	const maxChunkedDataSize = 10 << 20 // 10MB
	if meta.Size > maxChunkedDataSize || meta.Size < 0 {
		return nil, fmt.Errorf("invalid chunked data size: %d", meta.Size)
	}

	const maxChunks = 500
	result := make([]byte, 0, meta.Size)
	for i := 0; len(result) < meta.Size; i++ {
		if i >= maxChunks {
			return nil, fmt.Errorf("too many chunks for key %s", key)
		}
		chunkKey := fmt.Sprintf("%s:chunk:%d", key, i)
		chunk, kvErr := p.API.KVGet(chunkKey)
		if kvErr != nil {
			return nil, fmt.Errorf("KVGet chunk %s: %s", chunkKey, kvErr.Error())
		}
		if chunk == nil {
			return nil, fmt.Errorf("missing chunk %s", chunkKey)
		}
		result = append(result, chunk...)
	}
	return result, nil
}

// deleteChunkedData removes all KV entries for a (possibly chunked) key.
func (p *Plugin) deleteChunkedData(key string) {
	metaData, _ := p.API.KVGet(key + ":meta")
	if metaData == nil {
		// Not chunked — just delete the single key.
		_ = p.API.KVDelete(key)
		return
	}

	var meta struct {
		Size      int `json:"size"`
		ChunkSize int `json:"chunk_size"`
	}
	if err := json.Unmarshal(metaData, &meta); err == nil {
		chunkCount := (meta.Size + meta.ChunkSize - 1) / meta.ChunkSize
		for i := 0; i < chunkCount; i++ {
			_ = p.API.KVDelete(fmt.Sprintf("%s:chunk:%d", key, i))
		}
	}
	_ = p.API.KVDelete(key + ":meta")
	_ = p.API.KVDelete(key) // clean up just in case
}

func readZipFile(fileMap map[string]*zip.File, name string) ([]byte, error) {
	// Try exact name first
	f, ok := fileMap[name]
	if !ok {
		// Try with path separators normalized
		normalized := filepath.ToSlash(name)
		for key, file := range fileMap {
			if filepath.ToSlash(key) == normalized || strings.HasSuffix(filepath.ToSlash(key), "/"+normalized) {
				f = file
				ok = true
				break
			}
		}
	}
	if !ok {
		return nil, fmt.Errorf("file not found in zip: %s", name)
	}

	if f.UncompressedSize64 > maxReadZipFileSize {
		return nil, fmt.Errorf("file %s too large: %d bytes", name, f.UncompressedSize64)
	}

	rc, err := f.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open %s: %w", name, err)
	}
	defer rc.Close()

	lr := io.LimitReader(rc, maxReadZipFileSize+1)
	data, err := io.ReadAll(lr)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", name, err)
	}
	if int64(len(data)) > maxReadZipFileSize {
		return nil, fmt.Errorf("file %s exceeds size limit", name)
	}
	return data, nil
}
