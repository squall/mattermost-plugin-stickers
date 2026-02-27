package main

import (
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/gorilla/mux"
	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin"
)

// Plugin implements the Mattermost plugin interface.
type Plugin struct {
	plugin.MattermostPlugin

	configurationLock sync.RWMutex
	router            *mux.Router
	store             *Store
}

// OnActivate is called when the plugin is activated.
func (p *Plugin) OnActivate() error {
	p.store = NewStore(p.API)
	p.InitAPI()

	if err := p.API.RegisterCommand(&model.Command{
		Trigger:          "sticker",
		AutoComplete:     true,
		AutoCompleteDesc: "Send and manage stickers",
		AutoCompleteHint: "[send <name> | list | create-pack <name>]",
	}); err != nil {
		return fmt.Errorf("failed to register command: %w", err)
	}

	return nil
}

// ServeHTTP handles HTTP requests to the plugin.
func (p *Plugin) ServeHTTP(c *plugin.Context, w http.ResponseWriter, r *http.Request) {
	if p.router == nil {
		http.Error(w, "plugin not initialized", http.StatusInternalServerError)
		return
	}
	p.router.ServeHTTP(w, r)
}

// ExecuteCommand handles slash command invocations.
func (p *Plugin) ExecuteCommand(c *plugin.Context, args *model.CommandArgs) (*model.CommandResponse, error) {
	parts := strings.Fields(args.Command)
	if len(parts) < 1 {
		return p.ephemeral("Usage: /sticker [send <name> | list | create-pack <name>]"), nil
	}

	// Remove the /sticker trigger
	if len(parts) == 1 {
		return p.ephemeral("Usage: /sticker [send <name> | list | create-pack <name>]"), nil
	}

	subcommand := parts[1]

	switch subcommand {
	case "send":
		return p.executeSend(args, parts[2:])
	case "list":
		return p.executeList(args)
	case "create-pack":
		return p.executeCreatePack(args, parts[2:])
	default:
		return p.ephemeral("Unknown subcommand. Usage: /sticker [send <name> | list | create-pack <name>]"), nil
	}
}

func (p *Plugin) executeSend(args *model.CommandArgs, params []string) (*model.CommandResponse, error) {
	if len(params) == 0 {
		return p.ephemeral("Usage: /sticker send <sticker name>"), nil
	}

	searchName := strings.Join(params, " ")
	searchLower := strings.ToLower(searchName)

	// Search through all accessible packs for matching sticker
	globalIDs, err := p.store.GetGlobalPackIDs()
	if err != nil {
		p.API.LogError("Failed to get global pack IDs", "error", err.Error())
	}
	userIDs, err := p.store.GetUserPackIDs(args.UserId)
	if err != nil {
		p.API.LogError("Failed to get user pack IDs", "error", err.Error(), "userId", args.UserId)
	}
	allPackIDs := append(globalIDs, userIDs...)

	for _, packID := range allPackIDs {
		stickers, err := p.store.GetPackStickers(packID)
		if err != nil {
			continue
		}
		for _, s := range stickers {
			if strings.ToLower(s.Name) == searchLower || strings.Contains(strings.ToLower(s.Name), searchLower) {
				// Found a match, send it
				packName := ""
				pack, err := p.store.GetStickerPack(packID)
				if err == nil && pack != nil {
					packName = pack.Name
				}

				post := &model.Post{
					UserId:    args.UserId,
					ChannelId: args.ChannelId,
					Type:      "custom_sticker",
					Props: model.StringInterface{
						"sticker_id":   s.ID,
						"sticker_name": s.Name,
						"pack_name":    packName,
					},
				}

				if _, appErr := p.API.CreatePost(post); appErr != nil {
					p.API.LogError("Failed to send sticker", "error", appErr.Error())
					return p.ephemeral("Failed to send sticker. Please try again."), nil
				}

				_ = p.store.AddRecentSticker(args.UserId, s.ID)

				return &model.CommandResponse{}, nil
			}
		}
	}

	return p.ephemeral(fmt.Sprintf("No sticker found matching \"%s\"", searchName)), nil
}

func (p *Plugin) executeList(args *model.CommandArgs) (*model.CommandResponse, error) {
	globalIDs, _ := p.store.GetGlobalPackIDs()
	userIDs, _ := p.store.GetUserPackIDs(args.UserId)

	var sb strings.Builder
	sb.WriteString("**Sticker Packs:**\n\n")

	if len(globalIDs) > 0 {
		sb.WriteString("**Global Packs:**\n")
		for _, id := range globalIDs {
			pack, err := p.store.GetStickerPack(id)
			if err != nil || pack == nil {
				continue
			}
			stickerIDs, _ := p.store.GetPackStickerIDs(id)
			sb.WriteString(fmt.Sprintf("- %s (%d stickers)\n", pack.Name, len(stickerIDs)))
		}
	}

	if len(userIDs) > 0 {
		sb.WriteString("\n**Your Packs:**\n")
		for _, id := range userIDs {
			pack, err := p.store.GetStickerPack(id)
			if err != nil || pack == nil {
				continue
			}
			stickerIDs, _ := p.store.GetPackStickerIDs(id)
			sb.WriteString(fmt.Sprintf("- %s (%d stickers)\n", pack.Name, len(stickerIDs)))
		}
	}

	if len(globalIDs) == 0 && len(userIDs) == 0 {
		sb.WriteString("No sticker packs available.")
	}

	return p.ephemeral(sb.String()), nil
}

func (p *Plugin) executeCreatePack(args *model.CommandArgs, params []string) (*model.CommandResponse, error) {
	if len(params) == 0 {
		return p.ephemeral("Usage: /sticker create-pack <name>"), nil
	}

	cfg := p.getConfiguration()
	if !cfg.AllowUserPacks && !p.isAdmin(args.UserId) {
		return p.ephemeral("User sticker packs are not allowed by the system administrator."), nil
	}

	packName := strings.Join(params, " ")

	if len(packName) > 100 {
		return p.ephemeral("Pack name too long (max 100 characters)"), nil
	}

	pack := &StickerPack{
		ID:        model.NewId(),
		Name:      packName,
		IsGlobal:  false,
		CreatorID: args.UserId,
		CreateAt:  model.GetMillis(),
	}

	if err := p.store.SaveStickerPack(pack); err != nil {
		p.API.LogError("Failed to create pack", "error", err.Error())
		return p.ephemeral("Failed to create pack. Please try again."), nil
	}

	if err := p.store.AddUserPack(args.UserId, pack.ID); err != nil {
		p.API.LogError("Failed to register pack", "error", err.Error())
		return p.ephemeral("Failed to register pack. Please try again."), nil
	}

	return p.ephemeral(fmt.Sprintf("Sticker pack \"%s\" created successfully! (ID: %s)", packName, pack.ID)), nil
}

func (p *Plugin) ephemeral(message string) *model.CommandResponse {
	return &model.CommandResponse{
		ResponseType: model.CommandResponseTypeEphemeral,
		Text:         message,
	}
}
