package cli

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/toklas495/pwnlog/internal/db"
)

const shotMaxAge = 60 * time.Second

// pending is a file waiting to be attached to a note.
type pending struct {
	name string
	mime string
	data []byte
}

func mimeOf(data []byte) string {
	n := len(data)
	if n > 512 {
		n = 512
	}
	return http.DetectContentType(data[:n])
}

// loadFiles reads every path up front, so a typo in the 3rd -f fails before
// any note is created.
func loadFiles(paths []string) ([]pending, error) {
	var out []pending
	for _, p := range paths {
		fi, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		if fi.IsDir() {
			return nil, fmt.Errorf("%s is a directory (attach files, or tar it first)", p)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		out = append(out, pending{name: filepath.Base(p), mime: mimeOf(data), data: data})
	}
	return out, nil
}

func storePending(store *db.Store, id int64, project string, ps []pending) (int, error) {
	for i, f := range ps {
		if _, err := store.AddAttachment(id, project, f.name, f.mime, f.data); err != nil {
			return i, err
		}
	}
	return len(ps), nil
}

func screenshotDirs(cfg *Config) []string {
	if len(cfg.ScreenshotDirs) > 0 {
		return cfg.ScreenshotDirs
	}
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		if up := os.Getenv("USERPROFILE"); up != "" {
			home = up
		}
		return []string{filepath.Join(home, "Pictures", "Screenshots")}
	case "darwin":
		return []string{filepath.Join(home, "Desktop")}
	}
	return []string{filepath.Join(home, "Pictures", "Screenshots"), filepath.Join(home, "Pictures")}
}

func isImageName(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg":
		return true
	}
	return false
}

// newestShot returns the newest image in the screenshot folders, but only if
// it is younger than 60 seconds, so --shot can never attach a stale file.
func newestShot(cfg *Config) (string, error) {
	var best string
	var bestMod time.Time
	dirs := screenshotDirs(cfg)
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !isImageName(e.Name()) {
				continue
			}
			info, err := e.Info()
			if err != nil || info.Size() == 0 {
				continue
			}
			if info.ModTime().After(bestMod) {
				bestMod, best = info.ModTime(), filepath.Join(dir, e.Name())
			}
		}
	}
	if best == "" {
		return "", fmt.Errorf("no screenshot found in %s (set screenshot_dirs in config.json)", strings.Join(dirs, ", "))
	}
	if time.Since(bestMod) > shotMaxAge {
		return "", fmt.Errorf("newest screenshot is older than 60s (%s); take a new one or use paste", best)
	}
	return best, nil
}
