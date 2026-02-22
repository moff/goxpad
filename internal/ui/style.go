package ui

import (
	"fmt"
	"strings"

	"github.com/gotk3/gotk3/gtk"
)

// ApplyStickerStyle injects CSS to change window background color
func ApplyStickerStyle(win *gtk.Window, tv *gtk.TextView, bgColor, textColor string) error {
	bg := strings.TrimSpace(bgColor)
	fg := strings.TrimSpace(textColor)

	// Fallback logic for existing stickers without text_color in JSON
	if bg == "" {
		bg = "#FFF9C4" // Default yellow
	}
	if fg == "" {
		fg = "#000000" // Default black
	}

	provider, err := gtk.CssProviderNew()
	if err != nil {
		return err
	}

	css := fmt.Sprintf(`
		window { 
			background-color: %s; 
		}
		textview, text { 
			background-color: %s;
			background-image: none;
			color: %s;
		}
	`, bg, bg, fg)

	if err := provider.LoadFromData(css); err != nil {
		return fmt.Errorf("css parsing error: %w", err)
	}

	winCtx, _ := win.GetStyleContext()
	winCtx.AddProvider(provider, gtk.STYLE_PROVIDER_PRIORITY_APPLICATION)

	tvCtx, _ := tv.GetStyleContext()
	tvCtx.AddProvider(provider, gtk.STYLE_PROVIDER_PRIORITY_APPLICATION)

	win.QueueDraw()
	return nil
}
