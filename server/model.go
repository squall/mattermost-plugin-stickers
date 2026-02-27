package main

// Sticker represents a single sticker image within a pack.
type Sticker struct {
	ID        string `json:"id"`
	PackID    string `json:"pack_id"`
	Name      string `json:"name"`
	Extension string `json:"extension"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	CreatorID string `json:"creator_id"`
	CreateAt  int64  `json:"create_at"`
	HasSound  bool   `json:"has_sound,omitempty"`
}

// StickerPack represents a collection of stickers.
type StickerPack struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CoverID   string    `json:"cover_id"`
	IsGlobal  bool      `json:"is_global"`
	CreatorID string    `json:"creator_id"`
	CreateAt  int64     `json:"create_at"`
	Stickers  []Sticker `json:"stickers,omitempty"`
	HasSound  bool      `json:"has_sound,omitempty"`
}

// LineProductInfo represents the parsed productInfo.meta from a Line sticker ZIP.
type LineProductInfo struct {
	PackageID           int                       `json:"packageId"`
	Title               map[string]string         `json:"title"`
	Author              map[string]string         `json:"author"`
	Stickers            []LineStickerInfo         `json:"stickers"`
	HasAnimation        bool                      `json:"hasAnimation"`
	HasSound            bool                      `json:"hasSound"`
	StickerResourceType string                    `json:"stickerResourceType"`
}

// LineStickerInfo represents a single sticker entry in productInfo.meta.
type LineStickerInfo struct {
	ID     int `json:"id"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Configuration captures the plugin's external configuration as set via the Mattermost server.
type Configuration struct {
	MaxStickerSizeKB   int  `json:"MaxStickerSizeKB"`
	MaxStickersPerPack int  `json:"MaxStickersPerPack"`
	AllowUserPacks     bool `json:"AllowUserPacks"`
}
