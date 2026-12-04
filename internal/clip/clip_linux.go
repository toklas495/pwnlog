//go:build linux

package clip

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"strings"
)

const hintBoth = "no clipboard tool found: install wl-clipboard (Wayland: sudo apt install wl-clipboard) or xclip (X11: sudo apt install xclip)"

// Read inspects the clipboard: Wayland (wl-paste) first when the session is
// Wayland, then X11 (xclip). Priority: files, image, text.
func Read() (Content, error) {
	wayland := os.Getenv("WAYLAND_DISPLAY") != "" ||
		strings.Contains(strings.ToLower(os.Getenv("XDG_SESSION_TYPE")), "wayland")
	if wayland && have("wl-paste") {
		return readWith(
			func() (string, error) { return out("wl-paste", "--list-types") },
			func(t string) ([]byte, error) { return outBytes("wl-paste", "--no-newline", "--type", t) },
		)
	}
	if have("xclip") {
		return readWith(
			func() (string, error) { return out("xclip", "-selection", "clipboard", "-t", "TARGETS", "-o") },
			func(t string) ([]byte, error) { return outBytes("xclip", "-selection", "clipboard", "-t", t, "-o") },
		)
	}
	if wayland {
		return Content{}, errors.New("wl-paste not found: sudo apt install wl-clipboard")
	}
	return Content{}, errors.New(hintBoth)
}

func readWith(list func() (string, error), get func(string) ([]byte, error)) (Content, error) {
	types, err := list()
	if err != nil {
		return Content{}, nil // empty clipboard
	}
	has := func(t string) bool {
		for _, l := range strings.Split(types, "\n") {
			if strings.TrimSpace(l) == t {
				return true
			}
		}
		return false
	}
	if has("text/uri-list") {
		if b, err := get("text/uri-list"); err == nil {
			if files := parseURIList(string(b)); len(files) > 0 {
				return Content{Kind: KindFiles, Files: files}, nil
			}
		}
	}
	for _, t := range []string{"image/png", "image/jpeg"} {
		if has(t) {
			if b, err := get(t); err == nil && len(b) > 0 {
				return Content{Kind: KindImage, Image: b}, nil
			}
		}
	}
	for _, t := range []string{"text/plain;charset=utf-8", "UTF8_STRING", "text/plain", "STRING", "TEXT"} {
		if has(t) {
			if b, err := get(t); err == nil && len(b) > 0 {
				return Content{Kind: KindText, Text: string(b)}, nil
			}
		}
	}
	return Content{}, nil
}

func have(name string) bool { _, err := exec.LookPath(name); return err == nil }

func out(name string, args ...string) (string, error) {
	b, err := outBytes(name, args...)
	return string(b), err
}

func outBytes(name string, args ...string) ([]byte, error) {
	var buf bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stdout = &buf
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
