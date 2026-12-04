// Package clip reads the system clipboard by shelling out to native tools
// (no cgo). Each OS has its own file behind a build tag; the parsing helpers
// live here so they can be tested everywhere.
package clip

import (
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/url"
	"strings"
)

// Kind says what the clipboard holds.
type Kind int

// Clipboard kinds.
const (
	KindNone Kind = iota
	KindText
	KindImage
	KindFiles
)

// Content is a clipboard snapshot.
type Content struct {
	Kind  Kind
	Text  string
	Image []byte // PNG (or JPEG) bytes when Kind == KindImage
	Files []string
}

// ErrUnavailable means this platform has no clipboard support.
var ErrUnavailable = errors.New("clipboard not supported on this platform")

// ImageExt picks a filename extension from the image magic bytes.
func ImageExt(b []byte) string {
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xD8 {
		return ".jpg"
	}
	return ".png"
}

// parseURIList turns the file:// lines of a text/uri-list into local paths.
func parseURIList(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || !strings.HasPrefix(line, "file:") {
			continue
		}
		u, err := url.Parse(line)
		if err != nil || u.Path == "" {
			continue
		}
		out = append(out, u.Path)
	}
	return out
}

// parseOsascriptData decodes `«data PNGf89504E47…»` as printed by osascript.
func parseOsascriptData(out string) []byte {
	out = strings.TrimSpace(out)
	i := strings.Index(out, "«data ")
	if i < 0 || !strings.HasSuffix(out, "»") {
		return nil
	}
	body := strings.TrimSuffix(out[i+len("«data "):], "»")
	if len(body) < 4 {
		return nil
	}
	b, err := hex.DecodeString(body[4:]) // skip the 4-char type code, e.g. PNGf
	if err != nil {
		return nil
	}
	return b
}

// parseWindowsOutput decodes the line protocol of the PowerShell helper:
// IMG:<base64 png> | FILE:<base64 utf8 path> (repeated) | TEXT:<base64 utf8>.
func parseWindowsOutput(out string) Content {
	var files []string
	var c Content
	for _, line := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		kind, val, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(val)
		if err != nil {
			continue
		}
		switch kind {
		case "IMG":
			if len(raw) > 0 {
				c = Content{Kind: KindImage, Image: raw}
			}
		case "FILE":
			files = append(files, string(raw))
		case "TEXT":
			if c.Kind == KindNone && len(raw) > 0 {
				c = Content{Kind: KindText, Text: string(raw)}
			}
		}
	}
	if len(files) > 0 {
		return Content{Kind: KindFiles, Files: files}
	}
	return c
}
