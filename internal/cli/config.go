package cli

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/toklas495/pwnlog/internal/db"
)

// Config is stored in <home>/config.json.
type Config struct {
	ActiveProject  string   `json:"active_project"`
	ScreenshotDirs []string `json:"screenshot_dirs,omitempty"`
}

func dataHome() (string, error) {
	if h := os.Getenv("PWNLOG_HOME"); h != "" {
		return filepath.Abs(h)
	}
	base, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, ".pwnlog"), nil
}

func loadConfig(home string) (*Config, error) {
	cfg := &Config{}
	data, err := os.ReadFile(filepath.Join(home, "config.json"))
	if err == nil {
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if !db.ValidProjectName(cfg.ActiveProject) {
		cfg.ActiveProject = "default"
	}
	return cfg, nil
}

func saveConfig(home string, cfg *Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(home, "config.json.tmp")
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(home, "config.json"))
}
