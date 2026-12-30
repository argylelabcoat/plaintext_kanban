package html

import (
	"strings"
	"testing"

	"argylelabcoat/plaintext/kanban/db"
)

func TestRenderBoardColorCoded(t *testing.T) {
	board := &db.Board{
		Name:     "Projects",
		Projects: []*db.Project{{Name: "House", Color: "#d97706"}},
		Columns: map[string][]db.Task{
			"now": {{Title: "Scrub wall", Description: "Loose chips.", ProjectName: "House", ProjectColor: "#d97706", Due: "2026-12-29"}},
		},
	}
	out, err := (&HtmlRenderer{}).RenderBoard(board)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"--c:#d97706", "House", "Scrub wall", "Now"} {
		if !strings.Contains(string(out), want) {
			t.Fatalf("output missing %q", want)
		}
	}
}
