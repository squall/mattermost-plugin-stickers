package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sync"
	"testing"

	"github.com/mattermost/mattermost/server/public/model"
	"github.com/mattermost/mattermost/server/public/plugin/plugintest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// bytesEqual compares two byte slices, treating nil and empty as equal.
func bytesEqual(a, b []byte) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	return bytes.Equal(a, b)
}

// mockKVStore is a thread-safe in-memory KV store for testing.
type mockKVStore struct {
	mu   sync.RWMutex
	data map[string][]byte
}

func newMockKVStore() *mockKVStore {
	return &mockKVStore{data: make(map[string][]byte)}
}

func setupTestStore(t *testing.T) (*Store, *plugintest.API) {
	t.Helper()
	kv := newMockKVStore()
	api := &plugintest.API{}

	api.On("KVGet", mock.AnythingOfType("string")).Return(
		func(key string) []byte {
			kv.mu.RLock()
			defer kv.mu.RUnlock()
			data := kv.data[key]
			return data
		},
		func(key string) *model.AppError {
			return nil
		},
	)

	api.On("KVSet", mock.AnythingOfType("string"), mock.Anything).Return(
		func(key string, value []byte) *model.AppError {
			kv.mu.Lock()
			defer kv.mu.Unlock()
			kv.data[key] = value
			return nil
		},
	)

	api.On("KVCompareAndSet", mock.AnythingOfType("string"), mock.Anything, mock.Anything).Return(
		func(key string, oldValue []byte, newValue []byte) bool {
			kv.mu.Lock()
			defer kv.mu.Unlock()
			current := kv.data[key]
			if bytesEqual(current, oldValue) {
				kv.data[key] = newValue
				return true
			}
			return false
		},
		func(key string, oldValue []byte, newValue []byte) *model.AppError {
			return nil
		},
	)

	api.On("KVDelete", mock.AnythingOfType("string")).Return(
		func(key string) *model.AppError {
			kv.mu.Lock()
			defer kv.mu.Unlock()
			delete(kv.data, key)
			return nil
		},
	)

	store := NewStore(api)
	return store, api
}

func TestStickerCRUD(t *testing.T) {
	store, _ := setupTestStore(t)

	sticker := &Sticker{
		ID:        model.NewId(),
		PackID:    model.NewId(),
		Name:      "test-sticker",
		Extension:    model.NewId(),
		Width:     128,
		Height:    128,
		CreatorID: model.NewId(),
		CreateAt:  model.GetMillis(),
	}

	t.Run("save and get sticker", func(t *testing.T) {
		err := store.SaveSticker(sticker)
		require.NoError(t, err)

		got, err := store.GetSticker(sticker.ID)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, sticker.ID, got.ID)
		assert.Equal(t, sticker.Name, got.Name)
		assert.Equal(t, sticker.Extension, got.Extension)
		assert.Equal(t, sticker.Width, got.Width)
		assert.Equal(t, sticker.Height, got.Height)
	})

	t.Run("get nonexistent sticker returns nil", func(t *testing.T) {
		got, err := store.GetSticker("nonexistent")
		require.NoError(t, err)
		assert.Nil(t, got)
	})

	t.Run("delete sticker", func(t *testing.T) {
		err := store.DeleteSticker(sticker.ID)
		require.NoError(t, err)

		got, err := store.GetSticker(sticker.ID)
		require.NoError(t, err)
		assert.Nil(t, got)
	})
}

func TestStickerPackCRUD(t *testing.T) {
	store, _ := setupTestStore(t)

	pack := &StickerPack{
		ID:        model.NewId(),
		Name:      "test-pack",
		IsGlobal:  true,
		CreatorID: model.NewId(),
		CreateAt:  model.GetMillis(),
	}

	t.Run("save and get pack", func(t *testing.T) {
		err := store.SaveStickerPack(pack)
		require.NoError(t, err)

		got, err := store.GetStickerPack(pack.ID)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, pack.ID, got.ID)
		assert.Equal(t, pack.Name, got.Name)
		assert.Equal(t, pack.IsGlobal, got.IsGlobal)
		// Stickers should not be stored inline
		assert.Nil(t, got.Stickers)
	})

	t.Run("save pack strips inline stickers", func(t *testing.T) {
		packWithStickers := &StickerPack{
			ID:   model.NewId(),
			Name: "pack-with-stickers",
			Stickers: []Sticker{
				{ID: "s1", Name: "sticker1"},
			},
			CreatorID: model.NewId(),
			CreateAt:  model.GetMillis(),
		}

		err := store.SaveStickerPack(packWithStickers)
		require.NoError(t, err)

		got, err := store.GetStickerPack(packWithStickers.ID)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Nil(t, got.Stickers)
	})

	t.Run("get nonexistent pack returns nil", func(t *testing.T) {
		got, err := store.GetStickerPack("nonexistent")
		require.NoError(t, err)
		assert.Nil(t, got)
	})

	t.Run("delete pack", func(t *testing.T) {
		err := store.DeleteStickerPack(pack.ID)
		require.NoError(t, err)

		got, err := store.GetStickerPack(pack.ID)
		require.NoError(t, err)
		assert.Nil(t, got)
	})
}

func TestPackStickerIDs(t *testing.T) {
	store, _ := setupTestStore(t)
	packID := model.NewId()

	t.Run("empty pack has no sticker IDs", func(t *testing.T) {
		ids, err := store.GetPackStickerIDs(packID)
		require.NoError(t, err)
		assert.Empty(t, ids)
	})

	t.Run("add stickers to pack", func(t *testing.T) {
		err := store.AddStickerToPack(packID, "s1")
		require.NoError(t, err)
		err = store.AddStickerToPack(packID, "s2")
		require.NoError(t, err)

		ids, err := store.GetPackStickerIDs(packID)
		require.NoError(t, err)
		assert.Equal(t, []string{"s1", "s2"}, ids)
	})

	t.Run("adding duplicate does nothing", func(t *testing.T) {
		err := store.AddStickerToPack(packID, "s1")
		require.NoError(t, err)

		ids, err := store.GetPackStickerIDs(packID)
		require.NoError(t, err)
		assert.Equal(t, []string{"s1", "s2"}, ids)
	})

	t.Run("remove sticker from pack", func(t *testing.T) {
		err := store.RemoveStickerFromPack(packID, "s1")
		require.NoError(t, err)

		ids, err := store.GetPackStickerIDs(packID)
		require.NoError(t, err)
		assert.Equal(t, []string{"s2"}, ids)
	})
}

func TestGlobalPacks(t *testing.T) {
	store, _ := setupTestStore(t)

	t.Run("initially empty", func(t *testing.T) {
		ids, err := store.GetGlobalPackIDs()
		require.NoError(t, err)
		assert.Empty(t, ids)
	})

	t.Run("add global packs", func(t *testing.T) {
		require.NoError(t, store.AddGlobalPack("p1"))
		require.NoError(t, store.AddGlobalPack("p2"))

		ids, err := store.GetGlobalPackIDs()
		require.NoError(t, err)
		assert.Equal(t, []string{"p1", "p2"}, ids)
	})

	t.Run("remove global pack", func(t *testing.T) {
		require.NoError(t, store.RemoveGlobalPack("p1"))

		ids, err := store.GetGlobalPackIDs()
		require.NoError(t, err)
		assert.Equal(t, []string{"p2"}, ids)
	})
}

func TestUserPacks(t *testing.T) {
	store, _ := setupTestStore(t)
	userID := model.NewId()

	t.Run("initially empty", func(t *testing.T) {
		ids, err := store.GetUserPackIDs(userID)
		require.NoError(t, err)
		assert.Empty(t, ids)
	})

	t.Run("add user packs", func(t *testing.T) {
		require.NoError(t, store.AddUserPack(userID, "p1"))
		require.NoError(t, store.AddUserPack(userID, "p2"))

		ids, err := store.GetUserPackIDs(userID)
		require.NoError(t, err)
		assert.Equal(t, []string{"p1", "p2"}, ids)
	})

	t.Run("remove user pack", func(t *testing.T) {
		require.NoError(t, store.RemoveUserPack(userID, "p1"))

		ids, err := store.GetUserPackIDs(userID)
		require.NoError(t, err)
		assert.Equal(t, []string{"p2"}, ids)
	})

	t.Run("different users have separate packs", func(t *testing.T) {
		otherUser := model.NewId()
		require.NoError(t, store.AddUserPack(otherUser, "p3"))

		ids1, err := store.GetUserPackIDs(userID)
		require.NoError(t, err)
		assert.Equal(t, []string{"p2"}, ids1)

		ids2, err := store.GetUserPackIDs(otherUser)
		require.NoError(t, err)
		assert.Equal(t, []string{"p3"}, ids2)
	})
}

func TestRecentStickers(t *testing.T) {
	store, _ := setupTestStore(t)
	userID := model.NewId()

	t.Run("initially empty", func(t *testing.T) {
		ids, err := store.GetRecentStickers(userID)
		require.NoError(t, err)
		assert.Empty(t, ids)
	})

	t.Run("add recent stickers", func(t *testing.T) {
		require.NoError(t, store.AddRecentSticker(userID, "s1"))
		require.NoError(t, store.AddRecentSticker(userID, "s2"))
		require.NoError(t, store.AddRecentSticker(userID, "s3"))

		ids, err := store.GetRecentStickers(userID)
		require.NoError(t, err)
		// Most recent first
		assert.Equal(t, []string{"s3", "s2", "s1"}, ids)
	})

	t.Run("adding existing sticker moves it to front", func(t *testing.T) {
		require.NoError(t, store.AddRecentSticker(userID, "s1"))

		ids, err := store.GetRecentStickers(userID)
		require.NoError(t, err)
		assert.Equal(t, []string{"s1", "s3", "s2"}, ids)
	})

	t.Run("max 20 recent stickers", func(t *testing.T) {
		for i := 0; i < 25; i++ {
			require.NoError(t, store.AddRecentSticker(userID, fmt.Sprintf("bulk-%d", i)))
		}

		ids, err := store.GetRecentStickers(userID)
		require.NoError(t, err)
		assert.Len(t, ids, maxRecentStickers)
		// Most recent should be first
		assert.Equal(t, "bulk-24", ids[0])
	})
}

func TestGetPackStickers(t *testing.T) {
	store, _ := setupTestStore(t)
	packID := model.NewId()

	// Create stickers and add to pack
	s1 := &Sticker{ID: model.NewId(), PackID: packID, Name: "cat"}
	s2 := &Sticker{ID: model.NewId(), PackID: packID, Name: "dog"}

	require.NoError(t, store.SaveSticker(s1))
	require.NoError(t, store.SaveSticker(s2))
	require.NoError(t, store.AddStickerToPack(packID, s1.ID))
	require.NoError(t, store.AddStickerToPack(packID, s2.ID))

	t.Run("returns full sticker objects", func(t *testing.T) {
		stickers, err := store.GetPackStickers(packID)
		require.NoError(t, err)
		assert.Len(t, stickers, 2)
		assert.Equal(t, "cat", stickers[0].Name)
		assert.Equal(t, "dog", stickers[1].Name)
	})

	t.Run("handles deleted stickers gracefully", func(t *testing.T) {
		require.NoError(t, store.DeleteSticker(s1.ID))

		stickers, err := store.GetPackStickers(packID)
		require.NoError(t, err)
		assert.Len(t, stickers, 1)
		assert.Equal(t, "dog", stickers[0].Name)
	})
}

func TestDeleteStickerPackCleansUpStickerList(t *testing.T) {
	store, _ := setupTestStore(t)
	packID := model.NewId()

	pack := &StickerPack{ID: packID, Name: "test-pack", CreatorID: model.NewId(), CreateAt: model.GetMillis()}
	require.NoError(t, store.SaveStickerPack(pack))
	require.NoError(t, store.AddStickerToPack(packID, "s1"))
	require.NoError(t, store.AddStickerToPack(packID, "s2"))

	require.NoError(t, store.DeleteStickerPack(packID))

	// Pack should be gone
	got, err := store.GetStickerPack(packID)
	require.NoError(t, err)
	assert.Nil(t, got)

	// Sticker list should also be gone
	ids, err := store.GetPackStickerIDs(packID)
	require.NoError(t, err)
	assert.Empty(t, ids)
}

// Verify JSON serialization roundtrip
func TestStickerJSON(t *testing.T) {
	sticker := &Sticker{
		ID:        "test-id",
		PackID:    "pack-id",
		Name:      "hello",
		Extension:    "file-id",
		Width:     256,
		Height:    256,
		CreatorID: "user-id",
		CreateAt:  1234567890,
	}

	data, err := json.Marshal(sticker)
	require.NoError(t, err)

	var got Sticker
	err = json.Unmarshal(data, &got)
	require.NoError(t, err)

	assert.Equal(t, sticker.ID, got.ID)
	assert.Equal(t, sticker.Name, got.Name)
	assert.Equal(t, sticker.Width, got.Width)
}
