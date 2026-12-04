package db

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// InsertResult is returned by InsertNote.
type InsertResult struct {
	ID int64
}

// InsertNote stores a note and its tags in one transaction.
func (s *Store) InsertNote(projectID int64, body, source string, tags []string) (InsertResult, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return InsertResult{}, err
	}
	res, err := tx.Exec(
		`INSERT INTO notes(project_id, created_at, body, source) VALUES (?,?,?,?)`,
		projectID, now(), body, source)
	if err != nil {
		tx.Rollback()
		return InsertResult{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		tx.Rollback()
		return InsertResult{}, err
	}
	seen := map[string]bool{}
	for _, t := range tags {
		if seen[t] {
			continue
		}
		seen[t] = true
		if _, err := tx.Exec(`INSERT INTO note_tags(note_id, tag) VALUES (?,?)`, id, t); err != nil {
			tx.Rollback()
			return InsertResult{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return InsertResult{}, err
	}
	return InsertResult{ID: id}, nil
}

func safeExt(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	if len(ext) < 2 || len(ext) > 8 {
		return ""
	}
	for _, r := range ext[1:] {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return ""
		}
	}
	return ext
}

// AbsPath resolves a stored relative path and refuses anything that would
// land outside the files directory.
func (s *Store) AbsPath(rel string) (string, error) {
	base := filepath.Join(s.home, "files")
	full := filepath.Join(base, filepath.FromSlash(rel))
	r, err := filepath.Rel(base, full)
	if err != nil || r == ".." || filepath.IsAbs(r) ||
		strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("unsafe attachment path %q", rel)
	}
	return full, nil
}

// AddAttachment stores data as files/<project>/<sha[:2]>/<sha><ext>. The name
// comes only from the content hash; origName is kept in the DB, never as a
// path. Identical content is written to disk once.
func (s *Store) AddAttachment(noteID int64, project, origName, mime string, data []byte) (string, error) {
	if !ValidProjectName(project) {
		return "", fmt.Errorf("invalid project name %q", project)
	}
	sum := sha256.Sum256(data)
	h := hex.EncodeToString(sum[:])
	rel := path.Join(project, h[:2], h+safeExt(origName))
	full, err := s.AbsPath(rel)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(full); errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			return "", err
		}
		tmp := full + ".tmp"
		if err := os.WriteFile(tmp, data, 0o600); err != nil {
			return "", err
		}
		if err := os.Rename(tmp, full); err != nil {
			os.Remove(tmp)
			return "", err
		}
	} else if err != nil {
		return "", err
	}
	_, err = s.db.Exec(
		`INSERT INTO files(note_id, rel_path, sha256, mime, size, orig_name, created_at)
		 VALUES (?,?,?,?,?,?,?)`,
		noteID, rel, h, mime, len(data), origName, now())
	return rel, err
}

// Note is one row of show/find output.
type Note struct {
	ID          int64
	CreatedAt   int64
	Body        string
	Tags        []string
	AttachCount int
}

// ShowQuery filters notes by project, tags and age.
type ShowQuery struct {
	Project string
	All     bool
	Tags    []string
	Limit   int
	Since   int64
}

// FindQuery is a substring search with optional filters.
type FindQuery struct {
	Query   string
	Project string
	All     bool
	Tags    []string
	Limit   int
}

type listFilter struct {
	where   []string
	args    []any
	project string
	all     bool
	tags    []string
	limit   int
}

// Show lists notes, newest first.
func (s *Store) Show(q ShowQuery) ([]Note, error) {
	f := listFilter{project: q.Project, all: q.All, tags: q.Tags, limit: q.Limit}
	if q.Since > 0 {
		f.where = append(f.where, `n.created_at>=?`)
		f.args = append(f.args, q.Since)
	}
	return s.list(f)
}

// Find searches note bodies for a substring (trigram FTS, LIKE for short
// queries or when FTS is unavailable).
func (s *Store) Find(q FindQuery) ([]Note, error) {
	useFTS := s.fts && len([]rune(q.Query)) >= 3
	notes, err := s.find(q, useFTS)
	if err != nil && useFTS {
		return s.find(q, false)
	}
	return notes, err
}

func (s *Store) find(q FindQuery, useFTS bool) ([]Note, error) {
	f := listFilter{project: q.Project, all: q.All, tags: q.Tags, limit: q.Limit}
	if useFTS {
		f.where = append(f.where, `n.id IN (SELECT rowid FROM notes_fts WHERE notes_fts MATCH ?)`)
		f.args = append(f.args, ftsEscape(q.Query))
	} else {
		f.where = append(f.where, `n.body LIKE ? ESCAPE '\'`)
		f.args = append(f.args, "%"+likeEscape(q.Query)+"%")
	}
	return s.list(f)
}

func (s *Store) list(f listFilter) ([]Note, error) {
	where := append([]string{}, f.where...)
	args := append([]any{}, f.args...)
	if !f.all {
		where = append(where, `n.project_id IN (SELECT id FROM projects WHERE name=?)`)
		args = append(args, f.project)
	}
	for _, t := range f.tags {
		where = append(where, `n.id IN (SELECT note_id FROM note_tags WHERE tag=?)`)
		args = append(args, t)
	}
	query := `SELECT n.id, n.created_at, n.body,
		(SELECT COUNT(*) FROM files x WHERE x.note_id=n.id) FROM notes n`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += ` ORDER BY n.created_at DESC, n.id DESC LIMIT ?`
	args = append(args, f.limit)

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	var out []Note
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.CreatedAt, &n.Body, &n.AttachCount); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for i := range out {
		tags, err := s.tagsFor(out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].Tags = tags
	}
	return out, nil
}

// ftsEscape turns the query into one FTS5 phrase so <, >, =, quotes and other
// punctuation are matched literally.
func ftsEscape(q string) string {
	return `"` + strings.ReplaceAll(q, `"`, `""`) + `"`
}

func likeEscape(q string) string {
	q = strings.ReplaceAll(q, `\`, `\\`)
	q = strings.ReplaceAll(q, `%`, `\%`)
	return strings.ReplaceAll(q, `_`, `\_`)
}

func (s *Store) tagsFor(noteID int64) ([]string, error) {
	rows, err := s.db.Query(`SELECT tag FROM note_tags WHERE note_id=? ORDER BY tag`, noteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tags []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

// Attachment is one file linked to a note.
type Attachment struct {
	ID       int64
	RelPath  string
	SHA256   string
	Mime     string
	Size     int
	OrigName string
}

// Attachments lists a note's files in insertion order.
func (s *Store) Attachments(noteID int64) ([]Attachment, error) {
	rows, err := s.db.Query(`
		SELECT id, rel_path, sha256, mime, size, orig_name FROM files
		WHERE note_id=? ORDER BY id`, noteID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Attachment
	for rows.Next() {
		var a Attachment
		if err := rows.Scan(&a.ID, &a.RelPath, &a.SHA256, &a.Mime, &a.Size, &a.OrigName); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// AddTags adds tags to an existing note, skipping ones it already has.
func (s *Store) AddTags(noteID int64, tags []string) error {
	for _, t := range tags {
		if _, err := s.db.Exec(`INSERT INTO note_tags(note_id, tag)
			SELECT ?, ? WHERE NOT EXISTS (SELECT 1 FROM note_tags WHERE note_id=? AND tag=?)`,
			noteID, t, noteID, t); err != nil {
			return err
		}
	}
	return nil
}

// LatestNote returns the newest note id of a project if it is less than
// maxAge seconds old, else 0.
func (s *Store) LatestNote(projectID int64, maxAgeSeconds int64) (int64, error) {
	var id, created int64
	err := s.db.QueryRow(`SELECT id, created_at FROM notes WHERE project_id=?
		ORDER BY created_at DESC, id DESC LIMIT 1`, projectID).Scan(&id, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if now()-created > maxAgeSeconds {
		return 0, nil
	}
	return id, nil
}
