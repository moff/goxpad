package config

import (
	"encoding/json"
	"fmt"
	"goxpad/internal/models"
	"os"
	"path/filepath"
)

var baseConfigDir string

const (
	appDir       = "goxpad"
	settingsFile = "settings.json"
	dataFile     = "data.json"
)

func getFilePath(name string) string {
	return filepath.Join(baseConfigDir, name)
}

// Init sets up the configuration directory path once [Link #4]
func Init() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("get home dir: %w", err)
	}
	baseConfigDir = filepath.Join(home, ".config", appDir)
	return os.MkdirAll(baseConfigDir, 0755)
}

func SaveSettings(s *models.AppSettings) error {
	return saveJSON(settingsFile, s)
}

func LoadSettings() (*models.AppSettings, error) {
	s := models.DefaultSettings()
	err := loadJSON(settingsFile, s)
	return s, err
}

func loadJSON(name string, v interface{}) error {
	path := getFilePath(name)
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	return json.NewDecoder(f).Decode(v)
}

func SaveStickers(d *models.DataStore) error {
	d.Mu.RLock()
	defer d.Mu.RUnlock()
	return saveJSON(dataFile, d)
}

func LoadStickers() (*models.DataStore, error) {
	d := &models.DataStore{Stickers: []*models.StickerConfig{}}
	err := loadJSON(dataFile, d)
	return d, err
}

func saveJSON(name string, data interface{}) error {
	b, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(getFilePath(name), b, 0644)
}
