package calculator

import (
	"strings"
	"testing"

	"github.com/sMteX/necromerger-helper/internal/data"
	"github.com/sMteX/necromerger-helper/internal/models"
)

type counts = map[models.LegendaryID]int

// layout fills the board cell by cell with the given items.
func layout(items ...models.ItemID) models.BoardState {
	var board models.BoardState
	for i, id := range items {
		board.Cells[i/models.BoardCols][i%models.BoardCols] = id
	}
	return board
}

func onBoard(board models.BoardState, id models.ItemID) int {
	n := 0
	for _, row := range board.Cells {
		for _, item := range row {
			if item == id {
				n++
			}
		}
	}
	return n
}

// checkFinished verifies that the route ends with the targets on the board, and
// that every step's counts agree with its board.
func checkFinished(t *testing.T, route *models.Route) models.RouteStep {
	t.Helper()
	for i, step := range route.Steps {
		if n := len(step.Board.Skully); n > models.SkullyLimit {
			t.Errorf("Step %d: %d items in Skully", i, n)
		}
		for _, l := range data.Legendaries {
			if got := onBoard(step.Board, models.ItemID(l.ID)); got != step.Owned[l.ID] {
				t.Errorf("Step %d: %d × %s on the board, but %d owned", i, got, l.Name, step.Owned[l.ID])
			}
		}
	}
	last := route.Steps[len(route.Steps)-1]
	for id, want := range route.Targets {
		if last.Owned[id] != want {
			t.Errorf("Expected %d × %s at the end, got %d (%v)", want, id, last.Owned[id], route.Warnings)
		}
	}
	return last
}

func TestRouteReusesReturnedStation(t *testing.T) {
	route := PlanRoute(RouteInput{
		Board:  layout("necromerger"),
		Target: counts{models.Lich: 2},
		Runes:  map[models.RuneType]int{models.RuneIce: 1000},
	})
	last := checkFinished(t, route)

	// 2 × Grave 5 for the first, then 15 × Grave 1 and a Grave 5 for the second
	if got := route.Cost[models.RuneIce]; got != 640+620 {
		t.Errorf("Expected 1260 Ice, got %d", got)
	}
	if got := last.Runes[models.RuneIce]; got != -260 {
		t.Errorf("Expected to be 260 Ice short, got %d", got)
	}
	if len(last.Board.Skully) != 1 {
		t.Errorf("Expected one Grave left in Skully, got %v", last.Board.Skully)
	}
	text := strings.Join(last.Actions, "\n")
	if !strings.Contains(text, "take Grave 1 out of Skully, buy 15 × Grave 1 (300 Ice)") ||
		!strings.Contains(text, "Buy Grave 5 (320 Ice).") {
		t.Errorf("Expected the returned Grave to be reused:\n%s", text)
	}
}

// freeInOnePiece reports whether the free cells follow one another, row by row.
func freeInOnePiece(board models.BoardState) bool {
	stretches, free := 0, false
	for _, row := range board.Cells {
		for _, id := range row {
			if id == "" && !free {
				stretches++
			}
			free = id == ""
		}
	}
	return stretches <= 1
}

func TestRouteTidiesTheLair(t *testing.T) {
	var board models.BoardState
	board.Cells[1][2] = "portal_5"
	board.Cells[3][3] = "store_o"
	board.Cells[4][0] = "grave_3"
	board.Cells[5][5] = "cage"
	board.Cells[7][1] = "necromerger"

	route := PlanRoute(RouteInput{Board: board, Target: counts{models.Archdemon: 2, models.Lich: 2}})
	checkFinished(t, route)

	tidy := route.Steps[2]
	if !tidy.Rearranged || onBoard(tidy.Board, "cage") != 0 {
		t.Fatalf("Expected a tidy step after the clearing, got %q", tidy.Title)
	}
	first := tidy.Board.Cells[0]
	last := tidy.Board.Cells[models.BoardRows-1]
	if first[0] != "necromerger" || first[1] != "store_o" || last[6] != "grave_3" || last[5] != "portal_5" {
		t.Errorf("Unexpected arrangement: %v ... %v", first, last)
	}
	for i, step := range route.Steps[2:] {
		if !freeInOnePiece(step.Board) {
			t.Errorf("Step %d: free cells are split up: %v", i+2, step.Board.Cells)
		}
	}

	clearing := strings.Join(route.Steps[1].Actions, "\n")
	if !strings.Contains(clearing, "Cage — not part of the plan.") {
		t.Errorf("Expected the reason for the removal:\n%s", clearing)
	}
}

// builds counts the stations built from parts.
func builds(route *models.Route) int {
	n := 0
	for _, step := range route.Steps {
		for _, action := range step.Actions {
			if strings.HasPrefix(action, "Build ") {
				n++
			}
		}
	}
	return n
}

func TestRouteSpendsSpareRunes(t *testing.T) {
	// 3 Liches cost 1880 Ice at the least, with both returned Graves going into
	// the last one. Not building at all costs 40 more.
	for have, want := range map[int]struct{ cost, builds int }{
		0: {1880, 1}, 1919: {1880, 1}, 1920: {1920, 0}, 5000: {1920, 0},
	} {
		route := PlanRoute(RouteInput{
			Target: counts{models.Lich: 3},
			Runes:  map[models.RuneType]int{models.RuneIce: have},
		})
		checkFinished(t, route)
		if got := route.Cost[models.RuneIce]; got != want.cost {
			t.Errorf("With %d Ice: expected to spend %d, got %d", have, want.cost, got)
		}
		if got := builds(route); got != want.builds {
			t.Errorf("With %d Ice: expected %d builds, got %d", have, want.builds, got)
		}
		if got := route.Extra[models.RuneIce]; got != want.cost-1880 {
			t.Errorf("With %d Ice: expected %d extra, got %d", have, want.cost-1880, got)
		}
	}
}

func TestRouteStaysWithinSkullyLimit(t *testing.T) {
	target := counts{models.Lich: 14}

	// every returned Grave but the last gets used: 640 + 13 × 620
	route := PlanRoute(RouteInput{Target: target})
	checkFinished(t, route)
	if got := route.Cost[models.RuneIce]; got != 8700 {
		t.Errorf("Expected 8700 Ice, got %d", got)
	}
	if got := builds(route); got > 2 {
		t.Errorf("Expected at most 2 builds, got %d", got)
	}

	// with runes to spare, nothing is built and the overflow is thrown away
	rich := PlanRoute(RouteInput{Target: target, Runes: map[models.RuneType]int{models.RuneIce: 14 * 640}})
	checkFinished(t, rich)
	if got := builds(rich); got != 0 {
		t.Errorf("Expected no builds, got %d", got)
	}
}

// skullyRemovals counts the instructions to remove something from Skully.
func skullyRemovals(route *models.Route) int {
	n := 0
	for _, step := range route.Steps {
		for _, action := range step.Actions {
			if strings.HasPrefix(action, "Take out of Skully") {
				n++
			}
		}
	}
	return n
}

func TestRouteClearsSkullyOnlyWhenNeeded(t *testing.T) {
	// there is room, so the unused Supply Cupboard can stay
	small := PlanRoute(RouteInput{Target: counts{models.Gorgon: 2, models.Lich: 7}})
	last := checkFinished(t, small)
	if got := skullyRemovals(small); got != 0 {
		t.Errorf("Expected no removals, got %d", got)
	}
	if got := last.Board.Skully; len(got) != 2 || got[0] != "supply_cupboard_1" {
		t.Errorf("Expected the Supply Cupboard to stay under the Grave, got %v", got)
	}

	// seven types leave one each, and the Liches need most of Skully
	big := PlanRoute(RouteInput{Target: counts{
		models.Gorgon: 1, models.Harpy: 1, models.Reaper: 1, models.Cyclops: 1,
		models.Archdemon: 1, models.ShieldBot: 1, models.SoulStalker: 1, models.Lich: 7,
	}})
	checkFinished(t, big)
	if got := skullyRemovals(big); got == 0 || got >= 7 {
		t.Errorf("Expected only some of the 7 to be removed, got %d", got)
	}
}

func TestRouteDropsLeftoversWithSpareRunes(t *testing.T) {
	for have, want := range map[int]int{639: 560, 640: 640} {
		route := PlanRoute(RouteInput{
			Board:  layout("supply_cupboard_3"),
			Target: counts{models.Gorgon: 1},
			Runes:  map[models.RuneType]int{models.RunePoison: have},
		})
		checkFinished(t, route)
		if got := route.Cost[models.RunePoison]; got != want {
			t.Errorf("With %d Poison: expected to spend %d, got %d", have, want, got)
		}
	}
}

func TestRouteBuysDirectlyWithoutRoom(t *testing.T) {
	// five free cells are needed to build from parts, so leave four
	items := []models.ItemID{}
	for range models.BoardRows*models.BoardCols - 4 {
		items = append(items, "necromerger")
	}
	route := PlanRoute(RouteInput{Board: layout(items...), Target: counts{models.Lich: 2}})
	checkFinished(t, route)
	if got := route.Cost[models.RuneIce]; got != 1280 {
		t.Errorf("Expected 1280 Ice, got %d", got)
	}
}

func TestRouteStuck(t *testing.T) {
	items := []models.ItemID{}
	for range models.BoardRows*models.BoardCols - 1 {
		items = append(items, "necromerger")
	}
	route := PlanRoute(RouteInput{Board: layout(items...), Target: counts{models.Lich: 1}})
	if len(route.Warnings) != 1 || !strings.HasPrefix(route.Warnings[0], "Stuck") {
		t.Errorf("Expected to get stuck, got %v", route.Warnings)
	}
}

func TestRouteMutants(t *testing.T) {
	route := PlanRoute(RouteInput{Target: counts{models.TheCursed: 1, models.Lich: 1}})
	last := checkFinished(t, route)
	if got := onBoard(last.Board, "the_cursed"); got != 1 {
		t.Errorf("Expected The Cursed, got %d", got)
	}
}

func TestRouteClearsBoardAndCrate(t *testing.T) {
	board := layout("crate", "cage", "mana_golem_3", "store_o", "portal_5", "grave_3")
	board.Crate[0][0] = "grave_5"
	board.Crate[0][1] = "meteor_2"

	route := PlanRoute(RouteInput{Board: board, Target: counts{models.Lich: 1}})
	last := checkFinished(t, route)

	clearing := strings.Join(route.Steps[1].Actions, "\n")
	for _, want := range []string{"Cage", "Mana Golem 3", "Portal 5", "Meteor 2"} {
		if !strings.Contains(clearing, want) {
			t.Errorf("Expected %s to be removed:\n%s", want, clearing)
		}
	}
	// the crated Grave 5 is used, and the other is built from the Grave 3
	if got := route.Cost[models.RuneIce]; got != 12*20 {
		t.Errorf("Expected 240 Ice, got %d", got)
	}
	if onBoard(last.Board, "crate") != 0 || onBoard(last.Board, "store_o") != 1 {
		t.Errorf("Expected the Crate gone and Store-O kept: %v", last.Board.Cells[0])
	}
}

func TestRouteKeepsLastGrave(t *testing.T) {
	board := layout("crate", "grave_1", "grave_2")
	route := PlanRoute(RouteInput{Board: board, Target: counts{models.Gorgon: 1}})
	last := checkFinished(t, route)
	if onBoard(last.Board, "grave_2") != 1 || onBoard(last.Board, "grave_1") != 0 {
		t.Errorf("Expected only the higher Grave to stay: %v", last.Board.Cells[0])
	}
}

func TestRouteWholeRun(t *testing.T) {
	target := counts{
		models.Lich: 12, models.Gorgon: 6, models.Harpy: 4, models.Reaper: 3, models.Cyclops: 3, models.Archdemon: 4,
		models.TheCursed: 1, models.TheColossus: 1, models.TheInfernal: 1,
		models.RoboChicken: 4, models.ShieldBot: 4, models.SoulStalker: 8,
	}
	board := layout("necromerger", "unstable_rift", "store_o", "crate")
	board.Crate[0][0] = "supply_cupboard_5"
	route := PlanRoute(RouteInput{Board: board, Target: target})
	checkFinished(t, route)
	if len(route.Warnings) > 0 {
		t.Errorf("Unexpected warnings: %v", route.Warnings)
	}
	if last := route.Steps[len(route.Steps)-1]; !strings.HasPrefix(last.Title, "Make Lich") {
		t.Errorf("Expected Liches last, got %q", last.Title)
	}
}
