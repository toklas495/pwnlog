package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	_ "modernc.org/sqlite"
)

var projectNameRE = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// ValidProjectName reports whether name is a legal project name. "." and ".."
// are rejected so a project name can never escape the files directory.
func ValidProjectName(name string) bool {
	return name != "." && name != ".." && projectNameRE.MatchString(name)
}

// Store is the SQLite-backed note store.
type Store struct {
	db   *sql.DB
	home string
	fts  bool
}

// Open opens (and migrates) the database inside home.
func Open(home string) (*Store, error) {
	path := filepath.Join(home, "pwnlog.db")
	dsn := path + "?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)"
	raw, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	raw.SetMaxOpenConns(1)
	s := &Store{db: raw, home: home}
	if err := s.migrate(); err != nil {
		raw.Close()
		return nil, err
	}
	s.fts = s.setupFTS()
	for _, suffix := range []string{"", "-wal", "-shm"} {
		os.Chmod(path+suffix, 0o600) // best effort
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// FTS reports whether trigram full-text search is active.
func (s *Store) FTS() bool { return s.fts }

func (s *Store) migrate() error {
	var cur int
	if err := s.db.QueryRow(`PRAGMA user_version`).Scan(&cur); err != nil {
		return err
	}
	for v := cur; v < len(migrations); v++ {
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		for _, stmt := range migrations[v] {
			if _, err := tx.Exec(stmt); err != nil {
				tx.Rollback()
				return fmt.Errorf("migration v%d: %w", v+1, err)
			}
		}
		if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, v+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// setupFTS creates the trigram index on first use. It returns false when the
// SQLite build has no FTS5/trigram, in which case callers use LIKE.
func (s *Store) setupFTS() bool {
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE name='notes_fts'`).Scan(&n); err != nil {
		return false
	}
	if n > 0 {
		return true
	}
	if _, err := s.db.Exec(`CREATE VIRTUAL TABLE notes_fts USING fts5(
		body, content='notes', content_rowid='id', tokenize='trigram')`); err != nil {
		return false
	}
	stmts := []string{
		`CREATE TRIGGER notes_ai AFTER INSERT ON notes BEGIN
			INSERT INTO notes_fts(rowid, body) VALUES (new.id, new.body); END`,
		`CREATE TRIGGER notes_ad AFTER DELETE ON notes BEGIN
			INSERT INTO notes_fts(notes_fts, rowid, body) VALUES ('delete', old.id, old.body); END`,
		`CREATE TRIGGER notes_au AFTER UPDATE ON notes BEGIN
			INSERT INTO notes_fts(notes_fts, rowid, body) VALUES ('delete', old.id, old.body);
			INSERT INTO notes_fts(rowid, body) VALUES (new.id, new.body); END`,
		`INSERT INTO notes_fts(notes_fts) VALUES ('rebuild')`,
	}
	for _, stmt := range stmts {
		if _, err := s.db.Exec(stmt); err != nil {
			s.db.Exec(`DROP TABLE IF EXISTS notes_fts`)
			return false
		}
	}
	return true
}

func now() int64 { return time.Now().UTC().Unix() }

// EnsureProject returns the project's id, creating it when missing.
func (s *Store) EnsureProject(name string) (int64, error) {
	if !ValidProjectName(name) {
		return 0, fmt.Errorf("invalid project name %q (letters, digits, . _ - max 64)", name)
	}
	var id int64
	err := s.db.QueryRow(`SELECT id FROM projects WHERE name=?`, name).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	res, err := s.db.Exec(`INSERT INTO projects(name, created_at) VALUES (?,?)`, name, now())
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ProjectRow is one line of the projects listing.
type ProjectRow struct {
	Name      string
	NoteCount int
}

// ListProjects returns every project with its note count.
func (s *Store) ListProjects() ([]ProjectRow, error) {
	rows, err := s.db.Query(`
		SELECT p.name, COUNT(n.id) FROM projects p
		LEFT JOIN notes n ON n.project_id = p.id
		GROUP BY p.id ORDER BY p.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProjectRow
	for rows.Next() {
		var r ProjectRow
		if err := rows.Scan(&r.Name, &r.NoteCount); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// BackupTo writes a consistent copy of the database to dest (must not exist).
func (s *Store) BackupTo(dest string) error {
	if _, err := s.db.Exec(`VACUUM INTO ?`, dest); err != nil {
		return err
	}
	os.Chmod(dest, 0o600)
	return nil
}
