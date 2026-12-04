package cli

import (
	"errors"
	"strings"
	"time"

	"github.com/toklas495/pwnlog/internal/clip"
	"github.com/toklas495/pwnlog/internal/db"
)

const pasteLinkWindow = 600 // seconds

func cmdPaste(home string, cfg *Config, args []string) error {
	p, err := parseArgs(args, []flagSpec{
		{name: "t", hasValue: true}, {name: "p", hasValue: true}, {name: "no-tags"},
	})
	if err != nil {
		return err
	}
	project, err := pickProject(p, cfg)
	if err != nil {
		return err
	}
	c, err := clip.Read()
	if err != nil {
		return err
	}
	var flagTags []string
	for _, v := range p.getAll("t") {
		flagTags = append(flagTags, parseTagList(v)...)
	}
	store, err := openStore(home)
	if err != nil {
		return err
	}
	defer store.Close()
	id, tags, n, err := savePaste(store, project, c, strings.Join(p.positional, " "), flagTags, p.has("no-tags"))
	if err != nil {
		return err
	}
	reportSaved(id, project, tags, n)
	return nil
}

// savePaste stores clipboard content. Tags come only from the typed prefix and
// -t, never from the clipboard itself (it is data, not a note).
//   - text: becomes the body (prefix first, on its own line)
//   - image/files with no prefix: attach to the project's latest note if it is
//     under 10 minutes old, otherwise create a new note
//   - image/files with a prefix: always a new note
func savePaste(store *db.Store, project string, c clip.Content, prefix string, flagTags []string, noTags bool) (int64, []string, int, error) {
	pid, err := store.EnsureProject(project)
	if err != nil {
		return 0, nil, 0, err
	}
	prefix = strings.TrimSpace(prefix)
	var tags []string
	if !noTags {
		prefix, tags = parseTrailingTags(prefix)
	}
	tags = append(tags, flagTags...)
	prefix = strings.TrimSpace(prefix)

	var files []pending
	label := ""
	switch c.Kind {
	case clip.KindText:
		body := joinLines(prefix, strings.TrimRight(c.Text, "\r\n"))
		if strings.TrimSpace(body) == "" {
			return 0, nil, 0, errors.New("clipboard text is empty")
		}
		res, err := store.InsertNote(pid, body, "paste", tags)
		return res.ID, tags, 0, err
	case clip.KindImage:
		name := "paste-" + time.Now().Format("20060102-150405") + clip.ImageExt(c.Image)
		files = []pending{{name: name, mime: mimeOf(c.Image), data: c.Image}}
		label = "(pasted image)"
	case clip.KindFiles:
		if files, err = loadFiles(c.Files); err != nil {
			return 0, nil, 0, err
		}
		label = "(pasted files)"
	default:
		return 0, nil, 0, errors.New("clipboard is empty")
	}

	var id int64
	if prefix == "" {
		if id, err = store.LatestNote(pid, pasteLinkWindow); err != nil {
			return 0, nil, 0, err
		}
		if id > 0 {
			if err := store.AddTags(id, tags); err != nil {
				return 0, nil, 0, err
			}
		}
	}
	if id == 0 {
		body := prefix
		if body == "" {
			body = label
		}
		res, err := store.InsertNote(pid, body, "paste", tags)
		if err != nil {
			return 0, nil, 0, err
		}
		id = res.ID
	}
	n, err := storePending(store, id, project, files)
	return id, tags, n, err
}
