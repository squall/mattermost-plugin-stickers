package main

import (
	"encoding/json"
	"fmt"

	"github.com/mattermost/mattermost/server/public/plugin"
)

const (
	keySticker      = "sticker:%s"
	keyPack         = "pack:%s"
	keyPackStickers = "pack:%s:stickers"
	keyGlobalPacks  = "global_packs"
	keyUserPacks    = "user:%s:packs"
	keyUserRecent   = "user:%s:recent"

	maxRecentStickers = 20
)

// Store wraps the Mattermost KV store for sticker operations.
type Store struct {
	api plugin.API
}

// NewStore creates a new Store instance.
func NewStore(api plugin.API) *Store {
	return &Store{api: api}
}

// --- Sticker CRUD ---

func (s *Store) GetSticker(id string) (*Sticker, error) {
	key := fmt.Sprintf(keySticker, id)
	data, appErr := s.api.KVGet(key)
	if appErr != nil {
		return nil, fmt.Errorf("failed to get sticker %s: %s", id, appErr.Error())
	}
	if data == nil {
		return nil, nil
	}
	var sticker Sticker
	if err := json.Unmarshal(data, &sticker); err != nil {
		return nil, fmt.Errorf("failed to unmarshal sticker %s: %w", id, err)
	}
	return &sticker, nil
}

func (s *Store) SaveSticker(sticker *Sticker) error {
	key := fmt.Sprintf(keySticker, sticker.ID)
	data, err := json.Marshal(sticker)
	if err != nil {
		return fmt.Errorf("failed to marshal sticker: %w", err)
	}
	if appErr := s.api.KVSet(key, data); appErr != nil {
		return fmt.Errorf("failed to save sticker: %s", appErr.Error())
	}
	return nil
}

func (s *Store) DeleteSticker(id string) error {
	key := fmt.Sprintf(keySticker, id)
	if appErr := s.api.KVDelete(key); appErr != nil {
		return fmt.Errorf("failed to delete sticker %s: %s", id, appErr.Error())
	}
	return nil
}

// --- StickerPack CRUD ---

func (s *Store) GetStickerPack(id string) (*StickerPack, error) {
	key := fmt.Sprintf(keyPack, id)
	data, appErr := s.api.KVGet(key)
	if appErr != nil {
		return nil, fmt.Errorf("failed to get pack %s: %s", id, appErr.Error())
	}
	if data == nil {
		return nil, nil
	}
	var pack StickerPack
	if err := json.Unmarshal(data, &pack); err != nil {
		return nil, fmt.Errorf("failed to unmarshal pack %s: %w", id, err)
	}
	return &pack, nil
}

func (s *Store) SaveStickerPack(pack *StickerPack) error {
	key := fmt.Sprintf(keyPack, pack.ID)
	// Don't store stickers inline with the pack
	packCopy := *pack
	packCopy.Stickers = nil
	data, err := json.Marshal(&packCopy)
	if err != nil {
		return fmt.Errorf("failed to marshal pack: %w", err)
	}
	if appErr := s.api.KVSet(key, data); appErr != nil {
		return fmt.Errorf("failed to save pack: %s", appErr.Error())
	}
	return nil
}

func (s *Store) DeleteStickerPack(id string) error {
	key := fmt.Sprintf(keyPack, id)
	if appErr := s.api.KVDelete(key); appErr != nil {
		return fmt.Errorf("failed to delete pack %s: %s", id, appErr.Error())
	}
	// Also delete the sticker IDs list
	stickerListKey := fmt.Sprintf(keyPackStickers, id)
	if appErr := s.api.KVDelete(stickerListKey); appErr != nil {
		return fmt.Errorf("failed to delete pack stickers list %s: %s", id, appErr.Error())
	}
	return nil
}

// --- Pack Sticker IDs ---

func (s *Store) GetPackStickerIDs(packID string) ([]string, error) {
	key := fmt.Sprintf(keyPackStickers, packID)
	return s.getStringList(key)
}

func (s *Store) AddStickerToPack(packID, stickerID string) error {
	key := fmt.Sprintf(keyPackStickers, packID)
	return s.appendToStringList(key, stickerID)
}

func (s *Store) RemoveStickerFromPack(packID, stickerID string) error {
	key := fmt.Sprintf(keyPackStickers, packID)
	return s.removeFromStringList(key, stickerID)
}

// --- Global Packs ---

func (s *Store) GetGlobalPackIDs() ([]string, error) {
	return s.getStringList(keyGlobalPacks)
}

func (s *Store) AddGlobalPack(packID string) error {
	return s.appendToStringList(keyGlobalPacks, packID)
}

func (s *Store) RemoveGlobalPack(packID string) error {
	return s.removeFromStringList(keyGlobalPacks, packID)
}

// --- User Packs ---

func (s *Store) GetUserPackIDs(userID string) ([]string, error) {
	key := fmt.Sprintf(keyUserPacks, userID)
	return s.getStringList(key)
}

func (s *Store) AddUserPack(userID, packID string) error {
	key := fmt.Sprintf(keyUserPacks, userID)
	return s.appendToStringList(key, packID)
}

func (s *Store) RemoveUserPack(userID, packID string) error {
	key := fmt.Sprintf(keyUserPacks, userID)
	return s.removeFromStringList(key, packID)
}

// --- Recent Stickers ---

func (s *Store) GetRecentStickers(userID string) ([]string, error) {
	key := fmt.Sprintf(keyUserRecent, userID)
	return s.getStringList(key)
}

func (s *Store) AddRecentSticker(userID, stickerID string) error {
	key := fmt.Sprintf(keyUserRecent, userID)
	ids, err := s.getStringList(key)
	if err != nil {
		return err
	}

	// Remove if already exists (move to front)
	filtered := make([]string, 0, len(ids))
	for _, id := range ids {
		if id != stickerID {
			filtered = append(filtered, id)
		}
	}

	// Prepend
	newList := append([]string{stickerID}, filtered...)

	// Trim to max
	if len(newList) > maxRecentStickers {
		newList = newList[:maxRecentStickers]
	}

	return s.setStringList(key, newList)
}

// --- Convenience ---

// GetPackStickers returns full Sticker objects for a pack.
func (s *Store) GetPackStickers(packID string) ([]Sticker, error) {
	ids, err := s.GetPackStickerIDs(packID)
	if err != nil {
		return nil, err
	}
	stickers := make([]Sticker, 0, len(ids))
	for _, id := range ids {
		sticker, err := s.GetSticker(id)
		if err != nil {
			return nil, err
		}
		if sticker != nil {
			stickers = append(stickers, *sticker)
		}
	}
	return stickers, nil
}

// --- Internal helpers ---

func (s *Store) getStringList(key string) ([]string, error) {
	data, appErr := s.api.KVGet(key)
	if appErr != nil {
		return nil, fmt.Errorf("failed to get key %s: %s", key, appErr.Error())
	}
	if data == nil {
		return []string{}, nil
	}
	var list []string
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("failed to unmarshal list for key %s: %w", key, err)
	}
	return list, nil
}

func (s *Store) setStringList(key string, list []string) error {
	data, err := json.Marshal(list)
	if err != nil {
		return fmt.Errorf("failed to marshal list: %w", err)
	}
	if appErr := s.api.KVSet(key, data); appErr != nil {
		return fmt.Errorf("failed to set key %s: %s", key, appErr.Error())
	}
	return nil
}

func (s *Store) appendToStringList(key, value string) error {
	for retries := 0; retries < 5; retries++ {
		oldData, appErr := s.api.KVGet(key)
		if appErr != nil {
			return fmt.Errorf("failed to get key %s: %s", key, appErr.Error())
		}
		var list []string
		if oldData != nil {
			if err := json.Unmarshal(oldData, &list); err != nil {
				return fmt.Errorf("failed to unmarshal: %w", err)
			}
		}
		for _, v := range list {
			if v == value {
				return nil
			}
		}
		list = append(list, value)
		newData, err := json.Marshal(list)
		if err != nil {
			return fmt.Errorf("failed to marshal: %w", err)
		}
		ok, casErr := s.api.KVCompareAndSet(key, oldData, newData)
		if casErr != nil {
			return fmt.Errorf("failed to CAS: %s", casErr.Error())
		}
		if ok {
			return nil
		}
	}
	return fmt.Errorf("too many retries for key %s", key)
}

func (s *Store) removeFromStringList(key, value string) error {
	for retries := 0; retries < 5; retries++ {
		oldData, appErr := s.api.KVGet(key)
		if appErr != nil {
			return fmt.Errorf("failed to get key %s: %s", key, appErr.Error())
		}
		if oldData == nil {
			return nil
		}
		var list []string
		if err := json.Unmarshal(oldData, &list); err != nil {
			return fmt.Errorf("failed to unmarshal: %w", err)
		}
		newList := make([]string, 0, len(list))
		found := false
		for _, v := range list {
			if v == value {
				found = true
				continue
			}
			newList = append(newList, v)
		}
		if !found {
			return nil
		}
		newData, err := json.Marshal(newList)
		if err != nil {
			return fmt.Errorf("failed to marshal: %w", err)
		}
		ok, casErr := s.api.KVCompareAndSet(key, oldData, newData)
		if casErr != nil {
			return fmt.Errorf("failed to CAS: %s", casErr.Error())
		}
		if ok {
			return nil
		}
	}
	return fmt.Errorf("too many retries for key %s", key)
}
