package ui

import (
	"fmt"
	"goxpad/internal/config"
	"goxpad/internal/models"

	"github.com/gotk3/gotk3/gdk"
	"github.com/gotk3/gotk3/gtk"
)

type StickerWindow struct {
	window   *gtk.Window
	config   *models.StickerConfig
	settings *models.AppSettings
	store    *models.DataStore
	textview *gtk.TextView
}

func NewStickerWindow(cfg *models.StickerConfig, s *models.AppSettings, ds *models.DataStore) (*StickerWindow, error) {
	win, err := gtk.WindowNew(gtk.WINDOW_TOPLEVEL)
	if err != nil {
		return nil, fmt.Errorf("failed to create window: %w", err)
	}

	// Core window configuration
	win.SetTitle("goxpad")
	win.SetDecorated(false)      // Frameless window
	win.SetSkipTaskbarHint(true) // Hide from taskbar
	win.Move(cfg.X, cfg.Y)
	win.Resize(cfg.Width, cfg.Height)

	// Desktop persistence (Stick to Desktop)
	if s.StickToDesktop {
		win.SetTypeHint(gdk.WINDOW_TYPE_HINT_UTILITY)
		win.Stick()
		win.SetKeepBelow(true)
	}

	// Setup UI Components
	tv, err := gtk.TextViewNew()
	if err != nil {
		return nil, fmt.Errorf("failed to create textview: %w", err)
	}
	tv.SetWrapMode(gtk.WRAP_WORD_CHAR)

	// Set an ID for CSS targeting if needed, though we now use direct context
	tv.SetName("main-text-area")

	buf, err := tv.GetBuffer()
	if err != nil {
		return nil, fmt.Errorf("failed to get buffer: %w", err)
	}
	buf.SetText(cfg.Text)

	// Wrap TextView in a ScrolledWindow for large notes
	scr, err := gtk.ScrolledWindowNew(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create scroll: %w", err)
	}
	scr.Add(tv)
	win.Add(scr)

	// Initialize the StickerWindow instance with the textview pointer
	sw := &StickerWindow{
		window:   win,
		config:   cfg,
		settings: s,
		store:    ds,
		textview: tv, // Store pointer to apply isolated styles later
	}

	// Apply isolated CSS theme (Last step before rendering)
	// We pass 'tv' to ensure the color applies only to this specific note
	if err := ApplyStickerStyle(win, tv, cfg.BGColor, cfg.TextColor); err != nil {
		fmt.Printf("Initial style error for sticker %s: %v\n", cfg.ID, err)
	}

	// Connect signals and display
	sw.setupEvents(tv, buf)
	win.ShowAll()

	return sw, nil
}

func (sw *StickerWindow) setupEvents(tv *gtk.TextView, buf *gtk.TextBuffer) {
	tv.Connect("button-press-event", func(tv *gtk.TextView, event *gdk.Event) bool {
		eb := gdk.EventButton{Event: event}

		// Use bitwise AND to filter Control key
		isCtrl := eb.State()&gdk.CONTROL_MASK != 0

		if eb.Button() == 1 && isCtrl {
			// Start drag using the parent window pointer
			sw.window.BeginMoveDrag(eb.Button(), int(eb.XRoot()), int(eb.YRoot()), eb.Time())
			return true // Consume event
		}

		if eb.Button() == 3 {
			sw.showContextMenu()
			return true
		}
		return false
	})

	sw.window.Connect("configure-event", func() {
		x, y := sw.window.GetPosition()
		w, h := sw.window.GetSize()
		sw.store.Mu.Lock()
		sw.config.X, sw.config.Y, sw.config.Width, sw.config.Height = x, y, w, h
		sw.store.Mu.Unlock()
		config.SaveStickers(sw.store)
	})

	buf.Connect("changed", func() {
		start, end := buf.GetBounds()
		text, _ := buf.GetText(start, end, true)
		sw.store.Mu.Lock()
		sw.config.Text = text
		sw.store.Mu.Unlock()
		config.SaveStickers(sw.store)
	})
}

func (sw *StickerWindow) showContextMenu() {
	menu, _ := gtk.MenuNew()

	// Background color
	cItem, _ := gtk.MenuItemNewWithLabel("Background Color")
	cItem.Connect("activate", sw.selectColor)

	// Text color
	tItem, _ := gtk.MenuItemNewWithLabel("Text Color")
	tItem.Connect("activate", sw.selectTextColor)

	dItem, _ := gtk.MenuItemNewWithLabel("Delete")
	dItem.Connect("activate", sw.deleteSelf)

	menu.Append(cItem)
	menu.Append(tItem)
	menu.Append(dItem)
	menu.ShowAll()
	menu.PopupAtPointer(nil)
}

func (sw *StickerWindow) selectTextColor() {
	dlg, _ := gtk.ColorChooserDialogNew("Select Text Color", sw.window)
	defer dlg.Destroy()

	if gtk.ResponseType(dlg.Run()) == gtk.RESPONSE_OK {
		rgba := dlg.GetRGBA()
		hex := fmt.Sprintf("#%02x%02x%02x",
			uint8(rgba.GetRed()*255),
			uint8(rgba.GetGreen()*255),
			uint8(rgba.GetBlue()*255))

		sw.store.Mu.Lock()
		sw.config.TextColor = hex
		sw.store.Mu.Unlock()

		// Apply both colors to maintain consistency
		ApplyStickerStyle(sw.window, sw.textview, sw.config.BGColor, hex)
		config.SaveStickers(sw.store)
	}
}

func (sw *StickerWindow) selectColor() {
	dlg, err := gtk.ColorChooserDialogNew("Select Background Color", sw.window)
	if err != nil {
		fmt.Printf("Error: failed to create color dialog: %v\n", err)
		return
	}
	defer dlg.Destroy()

	if gtk.ResponseType(dlg.Run()) == gtk.RESPONSE_OK {
		rgba := dlg.GetRGBA()

		// Convert float64 components to hex string #RRGGBB
		hex := fmt.Sprintf("#%02x%02x%02x",
			uint8(rgba.GetRed()*255),
			uint8(rgba.GetGreen()*255),
			uint8(rgba.GetBlue()*255))

		// 1. Thread-safe update of the background color
		sw.store.Mu.Lock()
		sw.config.BGColor = hex
		sw.store.Mu.Unlock()

		// 2. Immediate UI update with BOTH background and current text color
		// This prevents the text color from resetting to system defaults
		if err := ApplyStickerStyle(sw.window, sw.textview, sw.config.BGColor, sw.config.TextColor); err != nil {
			fmt.Printf("Style update error: %v\n", err)
		}

		// 3. Persist changes to disk
		if err := config.SaveStickers(sw.store); err != nil {
			fmt.Printf("Failed to save stickers: %v\n", err)
		}
	}
}

func (sw *StickerWindow) deleteSelf() {
	sw.store.Mu.Lock()
	var next []*models.StickerConfig
	for _, s := range sw.store.Stickers {
		if s.ID != sw.config.ID {
			next = append(next, s)
		}
	}
	sw.store.Stickers = next
	sw.store.Mu.Unlock()
	if err := config.SaveStickers(sw.store); err != nil {
		fmt.Printf("Save error after deletion: %v\n", err)
	}
	sw.window.Close()
}
