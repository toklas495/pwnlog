package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/toklas495/pwnlog/internal/clip"
	"github.com/toklas495/pwnlog/internal/db"
)

func tmpStore(t *testing.T) (*db.Store, string) {
	t.Helper()
	home := t.TempDir()
	s, err := db.Open(home)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, home
}

var pngBytes = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A, 1, 2, 3}

func TestPasteTextTagsOnlyFromPrefix(t *testing.T) {
	s, _ := tmpStore(t)
	c := clip.Content{Kind: clip.KindText, Text: "GET /x HTTP/1.1\nHost: a #notatag\n"}
	id, tags, _, err := savePaste(s, "p", c, "idor on order_id #idor", []string{"extra"}, false)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := s.Show(db.ShowQuery{Project: "p", Limit: 5})
	if n[0].ID != id || n[0].Body != "idor on order_id\nGET /x HTTP/1.1\nHost: a #notatag" {
		t.Fatalf("body %q", n[0].Body)
	}
	if strings.Join(tags, ",") != "idor,extra" {
		t.Fatalf("tags %v", tags)
	}
}

func TestPasteImageLinksToRecentNoteElseNew(t *testing.T) {
	s, _ := tmpStore(t)
	img := clip.Content{Kind: clip.KindImage, Image: pngBytes}
	// no note yet: new note
	id1, _, n, err := savePaste(s, "p", img, "", nil, false)
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	// recent note exists: attaches to it
	id2, _, _, _ := savePaste(s, "p", img, "", nil, false)
	if id2 != id1 {
		t.Fatalf("expected attach to #%d, got #%d", id1, id2)
	}
	// with a prefix: always a new note
	id3, _, _, _ := savePaste(s, "p", img, "xss poc #xss", nil, false)
	if id3 == id1 {
		t.Fatal("prefix must create a new note")
	}
	if a, _ := s.Attachments(id3); len(a) != 1 || !strings.HasSuffix(a[0].RelPath, ".png") || a[0].Mime != "image/png" {
		t.Fatalf("attachment %+v", a)
	}
}

func TestPasteFilesAndMissingFile(t *testing.T) {
	s, _ := tmpStore(t)
	f := filepath.Join(t.TempDir(), "a b.txt")
	os.WriteFile(f, []byte("hello"), 0o600)
	_, _, n, err := savePaste(s, "p", clip.Content{Kind: clip.KindFiles, Files: []string{f}}, "poc", nil, false)
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if _, _, _, err := savePaste(s, "p", clip.Content{Kind: clip.KindFiles, Files: []string{f + ".nope"}}, "", nil, false); err == nil {
		t.Fatal("missing file must error")
	}
	if _, _, _, err := savePaste(s, "p", clip.Content{}, "", nil, false); err == nil {
		t.Fatal("empty clipboard must error")
	}
}

func TestNewestShot(t *testing.T) {
	dir := t.TempDir()
	cfg := &Config{ScreenshotDirs: []string{dir}}
	if _, err := newestShot(cfg); err == nil {
		t.Fatal("empty dir must error")
	}
	f := filepath.Join(dir, "Shot.PNG")
	os.WriteFile(f, []byte("x"), 0o600)
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("x"), 0o600)
	if p, err := newestShot(cfg); err != nil || p != f {
		t.Fatalf("got %q err=%v", p, err)
	}
	old := time.Now().Add(-2 * time.Minute)
	os.Chtimes(f, old, old)
	if _, err := newestShot(cfg); err == nil || !strings.Contains(err.Error(), "older than 60s") {
		t.Fatalf("stale must error, got %v", err)
	}
}

func TestAddFilesDedupeAndNoPartialNote(t *testing.T) {
	home := t.TempDir()
	t.Setenv("PWNLOG_HOME", home)
	src := t.TempDir()
	a := filepath.Join(src, "a.txt")
	os.WriteFile(a, []byte("same bytes"), 0o600)
	if err := Run([]string{"add", "two copies #misc", "-f", a, "-f", a, "-p", "demo"}); err != nil {
		t.Fatal(err)
	}
	if err := Run([]string{"add", "bad", "-f", a, "-f", a + ".missing", "-p", "demo"}); err == nil {
		t.Fatal("missing -f file must fail")
	}
	s, _ := db.Open(home)
	defer s.Close()
	notes, _ := s.Show(db.ShowQuery{Project: "demo", Limit: 10})
	if len(notes) != 1 || notes[0].AttachCount != 2 {
		t.Fatalf("notes %+v (failed add must not leave a note)", notes)
	}
	count := 0
	filepath.Walk(filepath.Join(home, "files"), func(_ string, fi os.FileInfo, _ error) error {
		if fi != nil && !fi.IsDir() {
			count++
		}
		return nil
	})
	if count != 1 {
		t.Fatalf("expected 1 file on disk, got %d", count)
	}
}
