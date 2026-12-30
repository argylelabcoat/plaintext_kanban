package db

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0775); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestLoadBoardMixesProjectsWithColors(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "house", "project.md"), "---\nName: House\nColor: #d97706\n---\n")
	write(t, filepath.Join(root, "house", "now", "wall.md"), "---\nTitle: Scrub wall\nDue: 2026-12-29\n---\n\nLoose chips only.\n")
	write(t, filepath.Join(root, "epyc", "project.md"), "---\nName: Epyc\nColor: #2563eb\n---\n")
	write(t, filepath.Join(root, "epyc", "active", "rack.md"), "---\nTitle: Rack NAS\n---\n\nCatalog drives.\n")
	write(t, filepath.Join(root, "epyc", "backlog", "old.md"), "---\nTitle: Legacy backlog card\n---\n\nBody with --- inside.\n")

	board, err := LoadBoard(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(board.Projects) != 2 {
		t.Fatalf("projects = %d, want 2", len(board.Projects))
	}
	now := board.Columns["now"]
	if len(now) != 2 {
		t.Fatalf("now cards = %d, want 2 (legacy active maps to now)", len(now))
	}
	colors := map[string]string{}
	for _, task := range now {
		colors[task.ProjectName] = task.ProjectColor
	}
	if colors["House"] != "#d97706" || colors["Epyc"] != "#2563eb" {
		t.Fatalf("colors = %v", colors)
	}
	if len(board.Columns["later"]) != 1 {
		t.Fatalf("later cards = %d, want 1 (legacy backlog maps to later)", len(board.Columns["later"]))
	}
}

func TestLoadBoardSingleProject(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "blocked", "x.md"), "---\nTitle: Waiting\n---\n\nOn parts.\n")
	board, err := LoadBoard(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(board.Columns["blocked"]) != 1 || board.Projects[0].Color == "" {
		t.Fatalf("board = %+v", board)
	}
}
