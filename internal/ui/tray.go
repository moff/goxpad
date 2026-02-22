package ui

import (
	"fmt"
	"goxpad/internal/config"
	"goxpad/internal/models"
	"os"
	"time"

	"github.com/getlantern/systray"
	"github.com/gotk3/gotk3/glib"
	"github.com/gotk3/gotk3/gtk"
)

func SetupTray(s *models.AppSettings, ds *models.DataStore) {
	onReady := func() {
		systray.SetTitle("goxpad")
		mNew := systray.AddMenuItem("New", "New Note")
		mStick := systray.AddMenuItemCheckbox("Stick", "On Desktop", s.StickToDesktop)
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("Quit", "Exit")

		go func() {
			for {
				select {
				case <-mNew.ClickedCh:
					glib.IdleAdd(func() { createNewSticker(s, ds) })
				case <-mStick.ClickedCh:
					s.StickToDesktop = !s.StickToDesktop
					if s.StickToDesktop {
						mStick.Check()
					} else {
						mStick.Uncheck()
					}
					config.SaveSettings(s)
				case <-mQuit.ClickedCh:
					// Try graceful exit first
					glib.IdleAdd(gtk.MainQuit)
					// Forced exit after a short delay if GTK is deadlocked
					time.Sleep(100 * time.Millisecond)
					os.Exit(0)
				}
			}
		}()
	}
	go systray.Run(onReady, func() {})
}

func createNewSticker(s *models.AppSettings, ds *models.DataStore) {
	ds.Mu.Lock()
	newSticker := &models.StickerConfig{
		ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
		Text:      "",
		X:         200,
		Y:         200,
		Width:     250,
		Height:    250,
		BGColor:   "#FFF9C4",
		TextColor: "#000000", // Explicitly set black for new notes
	}
	ds.Stickers = append(ds.Stickers, newSticker)
	ds.Mu.Unlock()

	NewStickerWindow(newSticker, s, ds)
	config.SaveStickers(ds)
}
