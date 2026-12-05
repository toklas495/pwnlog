package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
)

// DeleteNote removes a note (tags and file rows cascade) and returns its body.
// Attachments are stored by content hash, so one file can back several notes:
// a file is deleted from disk only when no other note still uses it.
func (s *Store) DeleteNote(id int64) (string, error) {
	var body string
	err := s.db.QueryRow(`SELECT body FROM notes WHERE id=?`, id).Scan(&body)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("note %d not found", id)
	}
	if err != nil {
		return "", err
	}
	rows, err := s.db.Query(`SELECT rel_path FROM files WHERE note_id=?`, id)
	if err != nil {
		return "", err
	}
	var rels []string
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			rows.Close()
			return "", err
		}
		rels = append(rels, r)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return "", err
	}
	if _, err := s.db.Exec(`DELETE FROM notes WHERE id=?`, id); err != nil {
		return "", err
	}
	for _, rel := range rels { // DB first, files after: a crash leaves junk, never dangling rows
		var used int
		if s.db.QueryRow(`SELECT COUNT(*) FROM files WHERE rel_path=?`, rel).Scan(&used) == nil && used == 0 {
			if full, err := s.AbsPath(rel); err == nil {
				os.Remove(full)
			}
		}
	}
	return body, nil
}

// DeleteProject removes a project, all its notes (cascade) and its files folder.
func (s *Store) DeleteProject(name string) error {
	if !ValidProjectName(name) {
		return fmt.Errorf("invalid project name %q", name)
	}
	res, err := s.db.Exec(`DELETE FROM projects WHERE name=?`, name)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("project %q not found", name)
	}
	dir, err := s.AbsPath(name) // files/<project>, per-project so nothing is shared
	if err != nil {
		return err
	}
	return os.RemoveAll(dir)
}
