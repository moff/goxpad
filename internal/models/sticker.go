package models

import "sync"

// StickerConfig defines individual sticker properties
type StickerConfig struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	BGColor   string `json:"bg_color"`
	TextColor string `json:"text_color"`
}

// DataStore provides thread-safe access to stickers collection
type DataStore struct {
	Mu       sync.RWMutex     `json:"-"`
	Stickers []*StickerConfig `json:"stickers"`
}
