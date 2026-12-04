package export

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/toklas495/pwnlog/internal/db"
)

// Options controls one export run.
type Options struct {
	Project string
	All     bool
	Tags    []string
	Since   int64
	Limit   int // 0 = no limit
	OutDir  string
	Redact  bool
}

// Result summarises a run.
type Result struct {
	Notes int
	Files int
	Path  string
}

// storedName is what AddAttachment produces: sha256 hex plus a short extension.
var storedName = regexp.MustCompile(`^[0-9a-f]{64}(\.[a-z0-9]{1,7})?$`)

// Run writes <OutDir>/notes.md and copies attachments to <OutDir>/files/.
func Run(store *db.Store, o Options) (Result, error) {
	if o.OutDir == "" {
		return Result{}, fmt.Errorf("export: output directory required")
	}
	if o.Limit <= 0 {
		o.Limit = math.MaxInt32
	}
	out, err := filepath.Abs(o.OutDir)
	if err != nil {
		return Result{}, err
	}
	filesDir := filepath.Join(out, "files")
	if err := os.MkdirAll(filesDir, 0o700); err != nil {
		return Result{}, err
	}
	notes, err := store.Show(db.ShowQuery{
		Project: o.Project, All: o.All, Tags: o.Tags, Limit: o.Limit, Since: o.Since,
	})
	if err != nil {
		return Result{}, err
	}
	var red *Redaction
	if o.Redact {
		red = NewRedaction()
	}
	mdPath := filepath.Join(out, "notes.md")
	f, err := os.OpenFile(mdPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return Result{}, err
	}
	w := bufio.NewWriter(f)
	res := Result{Path: mdPath}
	err = write(w, store, filesDir, notes, o, red, &res)
	if ferr := w.Flush(); err == nil {
		err = ferr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return res, err
}

func write(w *bufio.Writer, store *db.Store, filesDir string, notes []db.Note,
	o Options, red *Redaction, res *Result) error {
	title := o.Project
	if o.All {
		title = "all projects"
	}
	fmt.Fprintf(w, "# pwnlog export: %s\n\n_Generated %s_\n\n", title, time.Now().Format("2006-01-02 15:04"))
	if red != nil {
		fmt.Fprint(w, "> Redaction is best effort. Header values, bearer tokens, JWTs and common API keys "+
			"in notes and text attachments are replaced with `[REDACTED]`. "+
			"Images and binary files are NOT redacted. Review before sharing.\n\n")
	}
	for i := len(notes) - 1; i >= 0; i-- { // oldest first
		n := notes[i]
		body := n.Body
		if red != nil {
			body = red.Redact(body)
		}
		fmt.Fprintf(w, "## %s - #%d\n\n", time.Unix(n.CreatedAt, 0).Format("2006-01-02 15:04"), n.ID)
		if len(n.Tags) > 0 {
			fmt.Fprintf(w, "Tags: %s\n\n", strings.Join(n.Tags, ", "))
		}
		fmt.Fprintln(w, block(body, ""))
		atts, err := store.Attachments(n.ID)
		if err != nil {
			return err
		}
		for _, a := range atts {
			writeAttachment(w, store, filesDir, a, red, res)
		}
		fmt.Fprint(w, "---\n\n")
		res.Notes++
	}
	return nil
}

// writeAttachment copies one file and links it. Link targets are the stored
// hash name (checked against storedName); the original filename is only shown
// after being reduced to safe characters, so it cannot inject Markdown.
func writeAttachment(w *bufio.Writer, store *db.Store, filesDir string, a db.Attachment,
	red *Redaction, res *Result) {
	label := cleanName(a.OrigName)
	name := path.Base(a.RelPath)
	src, err := store.AbsPath(a.RelPath)
	if err != nil || !storedName.MatchString(name) {
		fmt.Fprintf(w, "(attachment %s skipped: unsafe stored path)\n\n", label)
		return
	}
	dst := filepath.Join(filesDir, name)
	isText := strings.HasPrefix(a.Mime, "text/")
	if isText && red != nil {
		err = copyRedacted(src, dst, red)
	} else {
		err = copyFile(src, dst)
	}
	if err != nil {
		fmt.Fprintf(w, "(attachment %s could not be copied)\n\n", label)
		return
	}
	res.Files++
	if isImageMime(a.Mime) {
		fmt.Fprintf(w, "![%s](files/%s)\n\n", label, name)
		return
	}
	fmt.Fprintf(w, "[%s](files/%s)\n\n", label, name)
	if isText {
		if pv := preview(dst, 50, 32<<10); pv != "" {
			fmt.Fprintln(w, block(pv, "text"))
		}
	}
}

func isImageMime(m string) bool {
	switch m {
	case "image/png", "image/jpeg", "image/gif", "image/webp":
		return true
	}
	return false
}

// cleanName keeps letters, digits and . _ - space, so a name like
// "x](http://evil)" cannot become Markdown.
func cleanName(n string) string {
	var b strings.Builder
	for _, r := range n {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '.', r == '_', r == '-', r == ' ':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
		if b.Len() >= 80 {
			break
		}
	}
	s := strings.TrimSpace(b.String())
	if s == "" {
		return "file"
	}
	return s
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// copyRedacted streams a text file line by line through the redactor.
func copyRedacted(src, dst string, red *Redaction) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	r := bufio.NewReaderSize(in, 64<<10)
	w := bufio.NewWriter(out)
	for {
		line, rerr := r.ReadString('\n')
		if line != "" {
			if _, err := w.WriteString(red.Redact(line)); err != nil {
				out.Close()
				return err
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			out.Close()
			return rerr
		}
	}
	if err := w.Flush(); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// preview returns up to maxLines lines (first maxBytes bytes) of a text file,
// or "" if it is not valid UTF-8.
func preview(p string, maxLines, maxBytes int) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	buf, _ := io.ReadAll(io.LimitReader(f, int64(maxBytes)))
	for i := 0; i < 3 && len(buf) > 0 && !utf8.Valid(buf); i++ {
		buf = buf[:len(buf)-1] // cut may have split a rune
	}
	if !utf8.Valid(buf) {
		return ""
	}
	s := string(buf)
	lines := strings.SplitAfter(s, "\n")
	if len(lines) > maxLines {
		s = strings.Join(lines[:maxLines], "") + "...\n"
	}
	return s
}
