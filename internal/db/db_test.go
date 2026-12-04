package db

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func openTemp(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestRoundTripAndTags(t *testing.T) {
	s := openTemp(t)
	pid, _ := s.EnsureProject("blinkit")
	res, err := s.InsertNote(pid, "found IDOR", "cli", []string{"idor", "idor", "finding"})
	if err != nil {
		t.Fatal(err)
	}
	notes, err := s.Show(ShowQuery{Project: "blinkit", Limit: 10, Tags: []string{"idor"}})
	if err != nil || len(notes) != 1 || notes[0].ID != res.ID || len(notes[0].Tags) != 2 {
		t.Fatalf("notes=%+v err=%v", notes, err)
	}
	other, _ := s.Show(ShowQuery{Project: "nope", Limit: 10})
	if len(other) != 0 {
		t.Fatal("project filter leaked")
	}
}

func TestFindSpecialCharsAndFilters(t *testing.T) {
	s := openTemp(t)
	if !s.FTS() {
		t.Log("trigram unavailable: exercising LIKE path only")
	}
	a, _ := s.EnsureProject("a")
	b, _ := s.EnsureProject("b")
	payloads := []string{`<img src=x onerror=alert(1)>`, `"><script>alert("x")</script>`, `id=1' OR '1'='1`, `100% sure_thing`}
	for _, p := range payloads {
		s.InsertNote(a, p, "cli", nil)
	}
	s.InsertNote(b, `<img src=x onerror=alert(1)> other project`, "cli", []string{"xss"})
	for _, q := range []string{"onerror=alert(1)", `<script>alert("x")`, `1' OR '1'='1`, "100%", "sure_thing", "ONERROR"} {
		n, err := s.Find(FindQuery{Query: q, Project: "a", Limit: 10})
		if err != nil || len(n) != 1 {
			t.Errorf("query %q in a: got %d (err=%v)", q, len(n), err)
		}
	}
	all, _ := s.Find(FindQuery{Query: "onerror", All: true, Limit: 10})
	if len(all) != 2 {
		t.Errorf("--all should see 2, got %d", len(all))
	}
	tagged, _ := s.Find(FindQuery{Query: "onerror", All: true, Tags: []string{"xss"}, Limit: 10})
	if len(tagged) != 1 {
		t.Errorf("tag filter got %d", len(tagged))
	}
}

func TestShortQueryUsesLike(t *testing.T) {
	s := openTemp(t)
	pid, _ := s.EnsureProject("p")
	s.InsertNote(pid, "abc", "cli", nil)
	n, err := s.Find(FindQuery{Query: "ab", Project: "p", Limit: 10})
	if err != nil || len(n) != 1 {
		t.Fatalf("got %d err=%v", len(n), err)
	}
}

func TestFTSStaysInSyncWithBackfill(t *testing.T) {
	home := t.TempDir()
	s, _ := Open(home)
	pid, _ := s.EnsureProject("p")
	s.InsertNote(pid, "persisted payload", "cli", nil)
	s.Close()
	s, err := Open(home)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	n, _ := s.Find(FindQuery{Query: "payload", Project: "p", Limit: 5})
	if len(n) != 1 {
		t.Fatalf("got %d", len(n))
	}
}

func TestAttachmentHashNameAndDedupe(t *testing.T) {
	s := openTemp(t)
	pid, _ := s.EnsureProject("p")
	n1, _ := s.InsertNote(pid, "one", "cli", nil)
	n2, _ := s.InsertNote(pid, "two", "cli", nil)
	data := []byte("same content")
	r1, err := s.AddAttachment(n1.ID, "p", "../../evil name.TXT", "text/plain", data)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := s.AddAttachment(n2.ID, "p", "other.txt", "text/plain", data)
	if err != nil {
		t.Fatalf("second link of same content failed: %v", err)
	}
	if r1 != r2 || strings.Contains(r1, "evil") || !strings.HasSuffix(r1, ".txt") {
		t.Fatalf("rel paths %q %q", r1, r2)
	}
	full, err := s.AbsPath(r1)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(full); string(b) != "same content" {
		t.Fatal("content wrong")
	}
	a1, _ := s.Attachments(n1.ID)
	a2, _ := s.Attachments(n2.ID)
	if len(a1) != 1 || len(a2) != 1 || a1[0].OrigName != "../../evil name.TXT" {
		t.Fatalf("rows %+v %+v", a1, a2)
	}
}

func TestPathContainment(t *testing.T) {
	s := openTemp(t)
	for _, bad := range []string{"../x", "a/../../x", "../../etc/passwd"} {
		if _, err := s.AbsPath(bad); err == nil {
			t.Errorf("%q should be refused", bad)
		}
	}
	if p, err := s.AbsPath("p/ab/abcd.txt"); err != nil || !strings.HasPrefix(p, filepath.Join(s.home, "files")) {
		t.Errorf("good path refused: %v", err)
	}
	if _, err := s.EnsureProject("../evil"); err == nil {
		t.Error("bad project accepted")
	}
	if _, err := s.AddAttachment(1, "..", "x", "text/plain", nil); err == nil {
		t.Error("bad project accepted for attachment")
	}
}

func TestBackup(t *testing.T) {
	s := openTemp(t)
	pid, _ := s.EnsureProject("p")
	s.InsertNote(pid, "x", "cli", nil)
	dest := filepath.Join(t.TempDir(), "b.db")
	if err := s.BackupTo(dest); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(dest); err != nil || fi.Size() == 0 {
		t.Fatal("backup missing")
	}
}
