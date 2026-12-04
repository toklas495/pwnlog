package cli

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/toklas495/pwnlog/internal/clip"
	"github.com/toklas495/pwnlog/internal/db"
	"github.com/toklas495/pwnlog/internal/popup"
)

func cmdQuick(home string, cfg *Config, args []string) error {
	p, err := parseArgs(args, []flagSpec{{name: "p", hasValue: true}})
	if err != nil {
		return err
	}
	project, err := pickProject(p, cfg)
	if err != nil {
		return err
	}
	// The popup still works without clipboard tools, so the error is ignored.
	c, _ := clip.Read()
	prefill, kind := "", ""
	switch c.Kind {
	case clip.KindText:
		prefill = c.Text
	case clip.KindImage:
		kind = "image"
	case clip.KindFiles:
		kind = "files"
	}
	store, err := openStore(home)
	if err != nil {
		return err
	}
	defer store.Close()
	if _, err := store.EnsureProject(project); err != nil {
		return err
	}
	res := popup.Run(popup.Options{
		Project: project, Prefill: prefill, ClipKind: kind, Idle: 60 * time.Second,
		OnSave: func(text string) (string, error) { return saveFromPopup(store, project, text, c) },
	})
	if res.Err != nil {
		return res.Err
	}
	if res.Saved {
		fmt.Println(res.Message)
	}
	return nil
}

// saveFromPopup stores what was typed plus any clipboard image/files.
// Trailing #tags in the box are tags. An empty box with an image/files on the
// clipboard behaves like `pwnlog paste` (latest recent note, else a new one).
func saveFromPopup(store *db.Store, project, text string, c clip.Content) (string, error) {
	typed := strings.TrimSpace(text)
	body, tags := parseTrailingTags(typed)
	body = strings.TrimSpace(body)
	hasAttach := c.Kind == clip.KindImage || c.Kind == clip.KindFiles

	if body == "" {
		if !hasAttach {
			return "", errors.New("nothing to save")
		}
		id, tags, n, err := savePaste(store, project, c, typed, nil, false)
		if err != nil {
			return "", err
		}
		return savedLine(id, project, tags, n), nil
	}

	var files []pending
	switch c.Kind {
	case clip.KindImage:
		name := "paste-" + time.Now().Format("20060102-150405") + clip.ImageExt(c.Image)
		files = []pending{{name: name, mime: mimeOf(c.Image), data: c.Image}}
	case clip.KindFiles:
		var err error
		if files, err = loadFiles(c.Files); err != nil {
			return "", err
		}
	}
	pid, err := store.EnsureProject(project)
	if err != nil {
		return "", err
	}
	res, err := store.InsertNote(pid, body, "popup", tags)
	if err != nil {
		return "", err
	}
	n, err := storePending(store, res.ID, project, files)
	if err != nil {
		return "", err
	}
	return savedLine(res.ID, project, tags, n), nil
}
