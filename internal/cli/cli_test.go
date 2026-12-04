package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/toklas495/pwnlog/internal/db"
)

func TestParseTrailingTags(t *testing.T) {
	cases := []struct {
		in, body string
		tags     []string
	}{
		{"cors on /api #cors #finding", "cors on /api", []string{"cors", "finding"}},
		{"GET /x#/admin", "GET /x#/admin", nil},
		{"<img src=x onerror=alert(1)>", "<img src=x onerror=alert(1)>", nil},
		{"payload #XSS", "payload", []string{"xss"}},
		{"#tag only", "#tag only", nil},
		{"", "", nil},
		{"#a #b #c", "", []string{"a", "b", "c"}},
		{"text #bad! tag", "text #bad! tag", nil},
		{"line1\nline2  keep\n#xss", "line1\nline2  keep", []string{"xss"}},
		{"curl http://x/#top #recon\n", "curl http://x/#top", []string{"recon"}},
	}
	for _, c := range cases {
		body, tags := parseTrailingTags(c.in)
		if body != c.body || !reflect.DeepEqual(tags, c.tags) {
			t.Errorf("%q => %q %v, want %q %v", c.in, body, tags, c.body, c.tags)
		}
	}
}

func TestParseTagList(t *testing.T) {
	got := parseTagList("#XSS, IDOR ,bad tag,ok")
	if !reflect.DeepEqual(got, []string{"xss", "idor", "ok"}) {
		t.Fatalf("got %v", got)
	}
}

func TestParseArgsFlagsAnywhere(t *testing.T) {
	specs := []flagSpec{{name: "t", hasValue: true}, {name: "all"}, {name: "n", hasValue: true}}
	p, err := parseArgs([]string{"hello", "-t", "xss,idor", "world", "--all", "-n=5", "--", "-x"}, specs)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p.positional, []string{"hello", "world", "-x"}) {
		t.Errorf("positional %v", p.positional)
	}
	if p.get("t", "") != "xss,idor" || !p.has("all") || p.get("n", "") != "5" {
		t.Errorf("values %v", p.values)
	}
	if _, err := parseArgs([]string{"-zzz"}, specs); err == nil {
		t.Error("unknown flag should fail")
	}
	if _, err := parseArgs([]string{"-t"}, specs); err == nil {
		t.Error("missing value should fail")
	}
}

func TestValidProjectName(t *testing.T) {
	for _, g := range []string{"blinkit", "a", "A.B_C-1", ".hidden"} {
		if !validProjectName(g) {
			t.Errorf("%q should be valid", g)
		}
	}
	for _, b := range []string{"", "has space", "a/b", "..", ".", `a\b`, strings.Repeat("a", 65)} {
		if validProjectName(b) {
			t.Errorf("%q should be invalid", b)
		}
	}
}

func TestIsSmallInline(t *testing.T) {
	if !isSmallInline("one line") || isSmallInline("a\nb") || isSmallInline(strings.Repeat("x", 3000)) {
		t.Error("inline threshold wrong")
	}
}

// End to end: piped multi-line data becomes ONE note with ONE attachment.
func TestAddPipeBecomesAttachment(t *testing.T) {
	home := t.TempDir()
	t.Setenv("PWNLOG_HOME", home)
	in := filepath.Join(home, "stdin.txt")
	if err := os.WriteFile(in, []byte("a.example.com\nb.example.com\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(in)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	old := os.Stdin
	os.Stdin = f
	defer func() { os.Stdin = old }()

	if err := Run([]string{"add", "internal scan #recon", "-p", "demo"}); err != nil {
		t.Fatal(err)
	}
	s, err := db.Open(home)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	notes, err := s.Show(db.ShowQuery{Project: "demo", Limit: 10})
	if err != nil || len(notes) != 1 {
		t.Fatalf("notes=%v err=%v", notes, err)
	}
	if !strings.HasPrefix(notes[0].Body, "internal scan\n(2 lines") || notes[0].Tags[0] != "recon" || notes[0].AttachCount != 1 {
		t.Errorf("note wrong: %+v", notes[0])
	}
	atts, _ := s.Attachments(notes[0].ID)
	full, err := s.AbsPath(atts[0].RelPath)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(full)
	if string(data) != "a.example.com\nb.example.com\n" {
		t.Errorf("attachment content %q", data)
	}
}

func TestAddRejectsBadProject(t *testing.T) {
	t.Setenv("PWNLOG_HOME", t.TempDir())
	if err := Run([]string{"add", "x", "-p", "../evil"}); err == nil {
		t.Fatal("path-like project must be rejected")
	}
}
