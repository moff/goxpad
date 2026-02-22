package models

// AppSettings stores global application configuration
type AppSettings struct {
	Autostart      bool `json:"autostart"`
	StickToDesktop bool `json:"stick_to_desktop"`
}

// DefaultSettings returns initial configuration values
func DefaultSettings() *AppSettings {
	return &AppSettings{
		Autostart:      false,
		StickToDesktop: true,
	}
}
