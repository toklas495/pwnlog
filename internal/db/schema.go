package db

var migrations = [][]string{
	{
		`CREATE TABLE projects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL UNIQUE,
			created_at INTEGER NOT NULL)`,
		`CREATE TABLE notes (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
			created_at INTEGER NOT NULL,
			body TEXT NOT NULL,
			source TEXT NOT NULL)`,
		`CREATE INDEX notes_project_idx ON notes(project_id, created_at)`,
		`CREATE TABLE note_tags (
			note_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
			tag TEXT NOT NULL)`,
		`CREATE INDEX note_tags_tag_idx ON note_tags(tag)`,
		`CREATE INDEX note_tags_note_idx ON note_tags(note_id)`,
		`CREATE TABLE files (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			note_id INTEGER NOT NULL REFERENCES notes(id) ON DELETE CASCADE,
			rel_path TEXT NOT NULL,
			sha256 TEXT NOT NULL,
			mime TEXT NOT NULL,
			size INTEGER NOT NULL,
			orig_name TEXT NOT NULL,
			created_at INTEGER NOT NULL)`,
		`CREATE INDEX files_note_idx ON files(note_id)`,
		`CREATE INDEX files_sha_idx ON files(sha256)`,
	},
}
