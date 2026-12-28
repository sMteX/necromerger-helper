package persistence

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/sMteX/necromerger-helper/internal/models"
)

func TestBoardRoundTrip(t *testing.T) {
	var board models.BoardState
	board.Cells[0][0] = "lich"
	board.Cells[7][6] = "crate"
	board.Crate[4][4] = "grave_5"
	board.Skully = []models.ItemID{"grave_1", "portal_1"}

	path := filepath.Join(t.TempDir(), "plan.json")
	if err := Save(path, FromModels(models.Plan{Board: board}, nil)); err != nil {
		t.Fatal(err)
	}
	saved, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := saved.ToModels().Board; !reflect.DeepEqual(got, board) {
		t.Errorf("Expected %v, got %v", board, got)
	}
}

// The Crate used to be 4 x 4.
func TestLoadSmallerCrate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "small.json")
	if err := os.WriteFile(path, []byte(`{"board": {"crate": [["grave_1"], ["", "lich"]]}}`), 0644); err != nil {
		t.Fatal(err)
	}
	saved, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	crate := saved.ToModels().Board.Crate
	if crate[0][0] != "grave_1" || crate[1][1] != "lich" || crate[4][4] != "" {
		t.Errorf("Unexpected Crate: %v", crate)
	}
}

func TestLoadPlanWithoutBoard(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.json")
	if err := os.WriteFile(path, []byte(`{"name": "old", "devourer_level": 100}`), 0644); err != nil {
		t.Fatal(err)
	}
	saved, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := saved.ToModels().Board; !reflect.DeepEqual(got, models.BoardState{}) {
		t.Errorf("Expected an empty board, got %v", got)
	}
}
