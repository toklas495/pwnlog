package db

import "testing"

func TestLatestNoteAndAddTags(t *testing.T) {
	s := openTemp(t)
	pid, _ := s.EnsureProject("p")
	if id, _ := s.LatestNote(pid, 600); id != 0 {
		t.Fatal("no notes yet")
	}
	res, _ := s.InsertNote(pid, "fresh", "cli", []string{"a"})
	if id, err := s.LatestNote(pid, 600); err != nil || id != res.ID {
		t.Fatalf("want %d got %d err=%v", res.ID, id, err)
	}
	s.db.Exec(`UPDATE notes SET created_at=created_at-700 WHERE id=?`, res.ID)
	if id, _ := s.LatestNote(pid, 600); id != 0 {
		t.Fatalf("stale note must be invisible, got %d", id)
	}
	if err := s.AddTags(res.ID, []string{"a", "b"}); err != nil {
		t.Fatal(err)
	}
	n, _ := s.Show(ShowQuery{Project: "p", Limit: 1})
	if len(n[0].Tags) != 2 {
		t.Fatalf("tags %v", n[0].Tags)
	}
}
