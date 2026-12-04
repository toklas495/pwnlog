//go:build darwin

package clip

import (
	"bytes"
	"os/exec"
	"strings"
)

// Read inspects the macOS clipboard. Text (pbpaste) is reliable; images and
// files are best-effort: pngpaste if installed, else osascript.
func Read() (Content, error) {
	if files := osaFiles(); len(files) > 0 {
		return Content{Kind: KindFiles, Files: files}, nil
	}
	if img := pngpaste(); len(img) > 0 {
		return Content{Kind: KindImage, Image: img}, nil
	}
	if o, err := run("osascript", "-e", "the clipboard as «class PNGf»"); err == nil {
		if img := parseOsascriptData(o); len(img) > 0 {
			return Content{Kind: KindImage, Image: img}, nil
		}
	}
	if o, err := run("pbpaste"); err == nil && o != "" {
		return Content{Kind: KindText, Text: o}, nil
	}
	return Content{}, nil
}

func pngpaste() []byte {
	if _, err := exec.LookPath("pngpaste"); err != nil {
		return nil
	}
	cmd := exec.Command("pngpaste", "-")
	var buf bytes.Buffer
	cmd.Stdout = &buf
	if cmd.Run() != nil {
		return nil
	}
	return buf.Bytes()
}

func osaFiles() []string {
	o, err := run("osascript", "-e", `set fl to the clipboard as {«class furl»}
set r to ""
repeat with f in fl
	set r to r & POSIX path of f & linefeed
end repeat
return r`)
	if err != nil {
		return nil
	}
	var files []string
	for _, l := range strings.Split(o, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			files = append(files, l)
		}
	}
	return files
}

func run(name string, args ...string) (string, error) {
	var buf bytes.Buffer
	cmd := exec.Command(name, args...)
	cmd.Stdout = &buf
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return buf.String(), nil
}
