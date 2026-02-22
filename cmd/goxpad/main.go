package main

import (
	"fmt"
	"goxpad/internal/config"
	"goxpad/internal/models"
	"goxpad/internal/ui"
	"log"
	"time"

	"github.com/gotk3/gotk3/gtk"
)

func main() {
	// Initialize GTK main loop
	gtk.Init(nil)

	// Setup configuration directory (~/.config/goxpad)
	if err := config.Init(); err != nil {
		log.Fatalf("Critical error: failed to initialize config: %v", err)
	}

	// Load application settings and existing stickers
	settings, err := config.LoadSettings()
	if err != nil {
		log.Printf("Warning: settings file error: %v", err)
	}

	store, err := config.LoadStickers()
	if err != nil {
		log.Printf("Warning: data file error: %v", err)
	}

	// Create a welcome sticker if the store is empty (First Run)
	if len(store.Stickers) == 0 {
		welcomeSticker := &models.StickerConfig{
			ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
			Text:      "Welcome to goxpad!\n\nUse Ctrl + Left Click to move.\nRight-click for options.",
			X:         150,
			Y:         150,
			Width:     250,
			Height:    250,
			BGColor:   "#FFF9C4",
			TextColor: "#000000", // Explicitly set default text color
		}

		store.Mu.Lock()
		store.Stickers = append(store.Stickers, welcomeSticker)
		store.Mu.Unlock()

		config.SaveStickers(store)
	}

	// Initialize windows for all stickers in the store
	for _, s := range store.Stickers {
		// s is already *models.StickerConfig
		if _, err := ui.NewStickerWindow(s, settings, store); err != nil {
			log.Printf("Error: failed to create sticker window [%s]: %v", s.ID, err)
		}
	}

	// Setup System Tray and start main loop
	ui.SetupTray(settings, store)

	// Blocks execution until gtk.MainQuit() is called
	gtk.Main()
}
