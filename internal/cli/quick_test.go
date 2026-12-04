package cli

import (
	"testing"

	"github.com/toklas495/pwnlog/internal/clip"
	"github.com/toklas495/pwnlog/internal/db"
)

func TestSaveFromPopup(t *testing.T) {
	s, _ := tmpStore(t)
	img := clip.Content{Kind: clip.KindImage, Image: pngBytes}

	if _, err := saveFromPopup(s, "p", "   ", clip.Content{}); err == nil {
		t.Fatal("empty box and empty clipboard must error")
	}
	if _, err := saveFromPopup(s, "p", "#xss", clip.Content{}); err == nil {
		t.Fatal("tags only, nothing attached, must error")
	}
	line, err := saveFromPopup(s, "p", "reflected xss on /search #xss #finding", img)
	if err != nil {
		t.Fatal(err)
	}
	if line != "#1 saved (p) [xss,finding] \U0001F4CE1" {
		t.Fatalf("line %q", line)
	}
	// empty box + image: attaches to the note from a moment ago
	if line, err = saveFromPopup(s, "p", "", img); err != nil || line != "#1 saved (p) \U0001F4CE1" {
		t.Fatalf("line %q err=%v", line, err)
	}
	// tags only + image: same note, tag added
	if _, err = saveFromPopup(s, "p", "#poc", img); err != nil {
		t.Fatal(err)
	}
	n, _ := s.Show(db.ShowQuery{Project: "p", Limit: 5})
	if len(n) != 1 || n[0].AttachCount != 3 || len(n[0].Tags) != 3 {
		t.Fatalf("notes %+v", n)
	}
	// plain text
	if _, err = saveFromPopup(s, "p", "note A #a", clip.Content{Kind: clip.KindText, Text: "ignored"}); err != nil {
		t.Fatal(err)
	}
}
