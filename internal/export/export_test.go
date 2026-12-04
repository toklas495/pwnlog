package export

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toklas495/pwnlog/internal/db"
)

func TestFenceLongerThanContent(t *testing.T) {
	for _, in := range []string{"hello", "a ` b", "```", "x ```` y"} {
		f := fenceFor(in)
		if len(f) < 3 || len(f) <= longestRun(in) {
			t.Errorf("fenceFor(%q)=%q too short", in, f)
		}
	}
	out := block("```\nevil\n```", "")
	if !strings.HasPrefix(out, "````\n") || !strings.HasSuffix(out, "\n````\n") {
		t.Fatalf("block not fenced safely: %q", out)
	}
}

func longestRun(s string) int {
	max, run := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			if run > max {
				max = run
			}
		} else {
			run = 0
		}
	}
	return max
}

func TestRedact(t *testing.T) {
	r := NewRedaction()
	jwt := "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.sig"
	aws := "AKIAABCDEFGHIJKLMNOP"
	cases := []struct{ in, secret string }{
		{"Authorization: Bearer abc123xyz", "abc123xyz"},
		{"curl -H 'Authorization: Bearer abc123xyz' https://x", "abc123xyz"},
		{"curl -H 'Cookie: sid=777; a=b' https://x", "sid=777"},
		{`{"Authorization": "Bearer abc123xyz"}`, "abc123xyz"},
		{"set-cookie: session=zzz999", "zzz999"},
		{"X-API-Key: k-12345", "k-12345"},
		{"token " + jwt, jwt},
		{"key " + aws, aws},
		{"GET /x?access_token=s3cr3tvalue&a=1", "s3cr3tvalue"},
	}
	for _, c := range cases {
		got := r.Redact(c.in)
		if strings.Contains(got, c.secret) {
			t.Errorf("leaked %q in %q", c.secret, got)
		}
		if !strings.Contains(got, "[REDACTED]") {
			t.Errorf("no marker in %q", got)
		}
	}
	if got := r.Redact("plain line\nAuthorization: x\nnext"); !strings.Contains(got, "plain line") ||
		!strings.Contains(got, "next") {
		t.Errorf("neighbouring lines damaged: %q", got)
	}
}

func TestCleanName(t *testing.T) {
	got := cleanName("evil](http://x).png")
	if strings.ContainsAny(got, "[]()/:") {
		t.Fatalf("unsafe label %q", got)
	}
	if cleanName("") != "file" {
		t.Fatal("empty name")
	}
}

func setup(t *testing.T) (*db.Store, int64) {
	t.Helper()
	st, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	pid, err := st.EnsureProject("demo")
	if err != nil {
		t.Fatal(err)
	}
	res, err := st.InsertNote(pid, "poc ```\nAuthorization: Bearer secret123\n```", "cli", []string{"idor"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddAttachment(res.ID, "demo", "req.txt", "text/plain; charset=utf-8",
		[]byte("Cookie: sid=abc\nhello\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddAttachment(res.ID, "demo", "evil](x).png", "image/png",
		[]byte("\x89PNG\r\n\x1a\nfake")); err != nil {
		t.Fatal(err)
	}
	return st, res.ID
}

func TestRunRedacted(t *testing.T) {
	st, _ := setup(t)
	out := filepath.Join(t.TempDir(), "out")
	r, err := Run(st, Options{Project: "demo", OutDir: out, Redact: true})
	if err != nil {
		t.Fatal(err)
	}
	if r.Notes != 1 || r.Files != 2 {
		t.Fatalf("result %+v", r)
	}
	md, err := os.ReadFile(filepath.Join(out, "notes.md"))
	if err != nil {
		t.Fatal(err)
	}
	s := string(md)
	for _, leak := range []string{"secret123", "sid=abc", "](x)"} {
		if strings.Contains(s, leak) {
			t.Errorf("notes.md contains %q", leak)
		}
	}
	if !strings.Contains(s, "````") {
		t.Error("body fence was not lengthened")
	}
	ents, err := os.ReadDir(filepath.Join(out, "files"))
	if err != nil || len(ents) != 2 {
		t.Fatalf("files dir: %v %d", err, len(ents))
	}
	for _, e := range ents {
		data, _ := os.ReadFile(filepath.Join(out, "files", e.Name()))
		if bytes.Contains(data, []byte("sid=abc")) {
			t.Errorf("copied file %s leaks cookie", e.Name())
		}
	}
}

func TestRunPlainKeepsContent(t *testing.T) {
	st, _ := setup(t)
	out := filepath.Join(t.TempDir(), "out")
	if _, err := Run(st, Options{Project: "demo", OutDir: out}); err != nil {
		t.Fatal(err)
	}
	md, _ := os.ReadFile(filepath.Join(out, "notes.md"))
	if !strings.Contains(string(md), "secret123") {
		t.Fatal("without --redact the note must be exported as is")
	}
}
