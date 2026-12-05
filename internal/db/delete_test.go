package db

import (
	"os"
	"testing"
)

func TestDeleteNoteKeepsSharedFile(t *testing.T) {
	s := openTemp(t)
	pid, _ := s.EnsureProject("p")
	n1, _ := s.InsertNote(pid, "one", "cli", []string{"x"})
	n2, _ := s.InsertNote(pid, "two", "cli", nil)
	rel, err := s.AddAttachment(n1.ID, "p", "a.txt", "text/plain", []byte("same"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddAttachment(n2.ID, "p", "b.txt", "text/plain", []byte("same")); err != nil {
		t.Fatal(err)
	}
	full, _ := s.AbsPath(rel)
	if body, err := s.DeleteNote(n1.ID); err != nil || body != "one" {
		t.Fatalf("body=%q err=%v", body, err)
	}
	if _, err := os.Stat(full); err != nil {
		t.Fatal("shared file was deleted while note two still uses it")
	}
	if _, err := s.DeleteNote(n2.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(full); !os.IsNotExist(err) {
		t.Fatal("unused file should be gone")
	}
	if _, err := s.DeleteNote(n2.ID); err == nil {
		t.Fatal("deleting a missing note should fail")
	}
}

func TestDeleteProject(t *testing.T) {
	s := openTemp(t)
	pid, _ := s.EnsureProject("gone")
	n, _ := s.InsertNote(pid, "x", "cli", nil)
	rel, _ := s.AddAttachment(n.ID, "gone", "a.txt", "text/plain", []byte("data"))
	full, _ := s.AbsPath(rel)
	if err := s.DeleteProject("gone"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(full); !os.IsNotExist(err) {
		t.Fatal("project files should be gone")
	}
	if err := s.DeleteProject("gone"); err == nil {
		t.Fatal("second delete should fail")
	}
}
