package calculator

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/sMteX/necromerger-helper/internal/data"
	"github.com/sMteX/necromerger-helper/internal/models"
)

// RouteInput is what the board route is planned from.
type RouteInput struct {
	Board        models.BoardState
	Target, Have map[models.LegendaryID]int
	Runes        map[models.RuneType]int
}

// keptItems can never be removed from the board.
var keptItems = map[models.ItemID]bool{"necromerger": true, "unstable_rift": true, "store_o": true}

type station struct {
	id    models.StationID
	level int
}

// stationItems are the stations that lead to a Legendary.
var stationItems = func() map[models.ItemID]station {
	items := make(map[models.ItemID]station)
	for _, recipe := range data.LegendaryRecipes {
		if recipe.StationID == "" {
			continue
		}
		for level := 1; level <= recipe.Levels; level++ {
			items[data.LeveledID(string(recipe.StationID), level)] = station{recipe.StationID, level}
		}
	}
	return items
}()

type cellRef struct{ row, col int }

// sources records where the parts of one max-level station came from.
type sources struct {
	lair, crate []models.ItemID
	skully      int
	bought      int
	boughtLevel int
	merged      bool
}

// boardSim plays the route on a copy of the board.
type boardSim struct {
	board    models.BoardState
	reserved map[cellRef]bool // cells holding the stations being worked on
	owned    map[models.LegendaryID]int
	merges   map[models.LegendaryID]int  // Mutants still to be merged
	skip     map[models.LegendaryID]int  // rebuilds from a returned station still to skip
	discard  map[models.LegendaryID]bool // skip even when Skully is full
	spent    map[models.RuneType]int
	buys     int      // stations bought, the measure of the work a route takes
	removed  int      // items removed from Skully, work that may be avoidable
	actions  []string // of the step being built
}

func (s boardSim) clone() boardSim {
	s.board.Skully = slices.Clone(s.board.Skully)
	s.reserved = maps.Clone(s.reserved)
	s.owned = maps.Clone(s.owned)
	s.merges = maps.Clone(s.merges)
	s.skip = maps.Clone(s.skip)
	s.spent = maps.Clone(s.spent)
	s.actions = slices.Clone(s.actions)
	return s
}

func (s *boardSim) note(format string, args ...any) {
	s.actions = append(s.actions, fmt.Sprintf(format, args...))
}

func (s *boardSim) at(c cellRef) *models.ItemID { return &s.board.Cells[c.row][c.col] }

// find returns the first cell of the board that holds the item and is not reserved.
func (s *boardSim) find(id models.ItemID) (cellRef, bool) {
	for row := range s.board.Cells {
		for col, item := range s.board.Cells[row] {
			if c := (cellRef{row, col}); item == id && !s.reserved[c] {
				return c, true
			}
		}
	}
	return cellRef{}, false
}

func (s *boardSim) findInCrate(id models.ItemID) (cellRef, bool) {
	for row := range s.board.Crate {
		for col, item := range s.board.Crate[row] {
			if item == id {
				return cellRef{row, col}, true
			}
		}
	}
	return cellRef{}, false
}

// put places the item on the first free cell of the board.
func (s *boardSim) put(id models.ItemID) (cellRef, bool) {
	c, ok := s.find("")
	if ok {
		*s.at(c) = id
	}
	return c, ok
}

func (s *boardSim) freeCells() int {
	n := 0
	for _, row := range s.board.Cells {
		for _, item := range row {
			if item == "" {
				n++
			}
		}
	}
	return n
}

func (s *boardSim) skullyTop() models.ItemID {
	if n := len(s.board.Skully); n > 0 {
		return s.board.Skully[n-1]
	}
	return ""
}

// hasParts reports whether there is anything below max level to build from.
func (s *boardSim) hasParts(id models.StationID, max int) bool {
	if s.skullyTop() == data.LeveledID(string(id), 1) {
		return true
	}
	for level := 1; level < max; level++ {
		item := data.LeveledID(string(id), level)
		if _, ok := s.find(item); ok {
			return true
		}
		if _, ok := s.findInCrate(item); ok {
			return true
		}
	}
	return false
}

func (s *boardSim) pay(id models.StationID, level int) {
	for rune, amount := range data.StationCosts[id] {
		s.spent[rune] += amount << (level - 1)
	}
}

// acquire gets a station of the given level onto the board and reserves it. It
// takes an existing one if there is one, and otherwise buys it or merges it from
// two of the level below. With useParts, leftovers and returned stations are
// used; without, a max-level station is bought directly, which needs less room.
func (s *boardSim) acquire(id models.StationID, level, max int, useParts bool, src *sources) (cellRef, bool) {
	item := data.LeveledID(string(id), level)

	if c, ok := s.find(item); ok {
		s.reserved[c] = true
		src.lair = append(src.lair, item)
		return c, true
	}
	if from, ok := s.findInCrate(item); ok {
		if c, ok := s.put(item); ok {
			s.board.Crate[from.row][from.col] = ""
			s.reserved[c] = true
			src.crate = append(src.crate, item)
			return c, true
		}
	}
	if level == 1 && useParts && s.skullyTop() == item {
		c, ok := s.put(item)
		if ok {
			s.board.Skully = s.board.Skully[:len(s.board.Skully)-1]
			s.reserved[c] = true
			src.skully++
		}
		return c, ok
	}
	if level == 1 || (level == max && !(useParts && s.hasParts(id, max))) {
		c, ok := s.put(item)
		if ok {
			s.pay(id, level)
			s.buys++
			s.reserved[c] = true
			src.bought++
			src.boughtLevel = level
		}
		return c, ok
	}

	a, ok := s.acquire(id, level-1, max, useParts, src)
	if !ok {
		return a, false
	}
	b, ok := s.acquire(id, level-1, max, useParts, src)
	if !ok {
		return b, false
	}
	*s.at(b) = ""
	*s.at(a) = item
	delete(s.reserved, b)
	src.merged = true
	return a, true
}

func itemName(id models.ItemID) string {
	if item, ok := data.ItemsByID[id]; ok {
		return item.Name
	}
	return string(id)
}

// counted lists items as e.g. "2 × Cage, Grave 3", in order of first appearance.
func counted(ids []models.ItemID) string {
	count := make(map[models.ItemID]int)
	var order []models.ItemID
	for _, id := range ids {
		if count[id] == 0 {
			order = append(order, id)
		}
		count[id]++
	}
	parts := make([]string, len(order))
	for i, id := range order {
		parts[i] = itemName(id)
		if count[id] > 1 {
			parts[i] = fmt.Sprintf("%d × %s", count[id], parts[i])
		}
	}
	return strings.Join(parts, ", ")
}

// price is what buying the stations costs, e.g. "640 Ice, 240 Moon".
func price(id models.StationID, level, count int) string {
	var parts []string
	for _, rune := range models.RuneTypes {
		if amount := data.StationCosts[id][rune]; amount > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", (amount<<(level-1))*count, rune))
		}
	}
	return strings.Join(parts, ", ")
}

// describe turns the sources of one station into an instruction.
func describe(id models.StationID, max int, src sources) string {
	target := itemName(data.LeveledID(string(id), max))
	if !src.merged {
		switch {
		case len(src.lair) > 0:
			return fmt.Sprintf("Use the %s in the Lair.", target)
		case len(src.crate) > 0:
			return fmt.Sprintf("Take %s out of the Crate.", target)
		}
		return fmt.Sprintf("Buy %s (%s).", target, price(id, max, 1))
	}

	var parts []string
	if src.skully > 0 {
		parts = append(parts, fmt.Sprintf("take %s out of Skully", counted(slices.Repeat(
			[]models.ItemID{data.LeveledID(string(id), 1)}, src.skully))))
	}
	if len(src.crate) > 0 {
		parts = append(parts, fmt.Sprintf("take %s out of the Crate", counted(src.crate)))
	}
	if len(src.lair) > 0 {
		parts = append(parts, fmt.Sprintf("use %s from the Lair", counted(src.lair)))
	}
	if src.bought > 0 {
		parts = append(parts, fmt.Sprintf("buy %d × %s (%s)", src.bought,
			itemName(data.LeveledID(string(id), src.boughtLevel)), price(id, src.boughtLevel, src.bought)))
	}
	return fmt.Sprintf("Build %s: %s. Merge pairs as you go.", target, strings.Join(parts, ", "))
}

// makeLegendary builds both stations and merges them.
func (s *boardSim) makeLegendary(id models.LegendaryID, useParts bool) bool {
	recipe := data.LegendaryRecipes[id]
	var cells [2]cellRef
	var parts [2]sources
	for i := range cells {
		c, ok := s.acquire(recipe.StationID, recipe.Levels, recipe.Levels, useParts, &parts[i])
		if !ok {
			return false
		}
		cells[i] = c
	}
	boughtWhole := func(src sources) bool { return !src.merged && src.bought == 1 }
	if boughtWhole(parts[0]) && boughtWhole(parts[1]) {
		s.note("Buy 2 × %s (%s).", itemName(data.LeveledID(string(recipe.StationID), recipe.Levels)),
			price(recipe.StationID, recipe.Levels, 2))
	} else {
		for _, src := range parts {
			s.note("%s", describe(recipe.StationID, recipe.Levels, src))
		}
	}

	// there has to be room for the station the merge gives back
	if recipe.ReturnsL1 && len(s.board.Skully) >= models.SkullyLimit {
		return false
	}
	// the result goes to the first free cell, next to what is already there
	*s.at(cells[0]), *s.at(cells[1]) = "", ""
	clear(s.reserved)
	s.put(models.ItemID(id))
	s.owned[id]++

	text := fmt.Sprintf("Merge the two %s → %s.",
		itemName(data.LeveledID(string(recipe.StationID), recipe.Levels)), itemName(models.ItemID(id)))
	if recipe.ReturnsL1 {
		l1 := data.LeveledID(string(recipe.StationID), 1)
		s.board.Skully = append(s.board.Skully, l1)
		text += fmt.Sprintf(" The %s it returns goes to Skully.", itemName(l1))
	}
	s.note("%s", text)
	s.mergeMutants()
	s.dropEmptyCrate()
	return true
}

// mergeMutants makes every planned Mutant whose two Legendaries are on the board.
func (s *boardSim) mergeMutants() {
	for _, l := range data.Legendaries {
		requires := data.LegendaryRecipes[l.ID].Requires
		if len(requires) != 2 {
			continue
		}
		for s.merges[l.ID] > 0 {
			a, okA := s.find(models.ItemID(requires[0]))
			b, okB := s.find(models.ItemID(requires[1]))
			if !okA || !okB {
				break
			}
			*s.at(a), *s.at(b) = "", ""
			s.put(models.ItemID(l.ID))
			s.owned[requires[0]]--
			s.owned[requires[1]]--
			s.owned[l.ID]++
			s.merges[l.ID]--
			s.note("Merge %s and %s → %s.", itemName(models.ItemID(requires[0])), itemName(models.ItemID(requires[1])), l.Name)
		}
	}
}

func (s *boardSim) crateEmpty() bool {
	return s.board.Crate == [models.CrateSize][models.CrateSize]models.ItemID{}
}

func (s *boardSim) dropEmptyCrate() {
	if c, ok := s.find(data.ItemCrate); ok && s.crateEmpty() {
		*s.at(c) = ""
		s.note("Remove the empty Crate — it would only take up a cell now.")
	}
}

// unitsNeeded is how many level 1 stations' worth each station type has to provide.
func unitsNeeded(toBuild map[models.LegendaryID]int) map[models.StationID]int {
	units := make(map[models.StationID]int)
	for id, count := range toBuild {
		recipe := data.LegendaryRecipes[id]
		units[recipe.StationID] += count << recipe.Levels
	}
	return units
}

type placed struct {
	cell    cellRef
	inCrate bool
	station station
}

// usefulCells picks the stations worth keeping: the highest levels first, up to
// what is still going to be built. For the types in whole, only max-level ones are
// worth it. The last Grave cannot be removed, so one stays in any case.
func (s *boardSim) usefulCells(toBuild map[models.LegendaryID]int, whole map[models.StationID]bool) (lair, crate map[cellRef]bool) {
	var stations []placed
	add := func(c cellRef, id models.ItemID, inCrate bool) {
		if st, ok := stationItems[id]; ok {
			stations = append(stations, placed{c, inCrate, st})
		}
	}
	for row := range s.board.Cells {
		for col, id := range s.board.Cells[row] {
			add(cellRef{row, col}, id, false)
		}
	}
	for row := range s.board.Crate {
		for col, id := range s.board.Crate[row] {
			add(cellRef{row, col}, id, true)
		}
	}
	// stable, so that the board goes before the Crate at equal levels
	slices.SortStableFunc(stations, func(a, b placed) int { return b.station.level - a.station.level })

	lair, crate = make(map[cellRef]bool), make(map[cellRef]bool)
	keep := func(p placed) {
		if p.inCrate {
			crate[p.cell] = true
		} else {
			lair[p.cell] = true
		}
	}
	units := unitsNeeded(toBuild)
	graveKept := false
	for _, p := range stations {
		size := 1 << (p.station.level - 1)
		if whole[p.station.id] && p.station.level < maxLevel(p.station.id) {
			continue
		}
		if units[p.station.id] >= size {
			units[p.station.id] -= size
			keep(p)
			graveKept = graveKept || p.station.id == models.StationGrave
		}
	}
	if !graveKept {
		if i := slices.IndexFunc(stations, func(p placed) bool { return p.station.id == models.StationGrave }); i >= 0 {
			keep(stations[i])
		}
	}
	return lair, crate
}

// clearBoard removes everything that is not going to be used.
func (s *boardSim) clearBoard(toBuild map[models.LegendaryID]int, whole map[models.StationID]bool) (warnings []string) {
	lair, crate := s.usefulCells(toBuild, whole)
	isLegendary := func(id models.ItemID) bool {
		_, ok := data.LegendariesById[models.LegendaryID(id)]
		return ok
	}

	units := unitsNeeded(toBuild)
	why := func(id models.ItemID) string {
		st, ok := stationItems[id]
		switch {
		case !ok:
			return "not part of the plan"
		case units[st.id] == 0:
			return fmt.Sprintf("no %s left to make", legendaryName(st.id))
		case whole[st.id] && st.level < maxLevel(st.id):
			return "you have runes to spare, so buying max level beats building on top of these"
		}
		return fmt.Sprintf("more than the %s left to make need", legendaryName(st.id))
	}

	var removed []models.ItemID
	for row := range s.board.Cells {
		for col, id := range s.board.Cells[row] {
			if id == "" || id == data.ItemCrate || keptItems[id] || isLegendary(id) || lair[cellRef{row, col}] {
				continue
			}
			s.board.Cells[row][col] = ""
			removed = append(removed, id)
		}
	}
	s.noteRemovals("Remove from the Lair:", removed, why)

	// without a Crate on the board, its grid holds nothing
	if _, ok := s.find(data.ItemCrate); !ok {
		if !s.crateEmpty() {
			warnings = append(warnings, "The Crate has items, but is not on the board. They are ignored.")
			s.board.Crate = [models.CrateSize][models.CrateSize]models.ItemID{}
		}
		return warnings
	}

	var junk []models.ItemID
	graveInLair := false
	for c := range lair {
		graveInLair = graveInLair || stationItems[*s.at(c)].id == models.StationGrave
	}
	for row := range s.board.Crate {
		for col, id := range s.board.Crate[row] {
			if id != "" && !crate[cellRef{row, col}] {
				junk = append(junk, id)
				s.board.Crate[row][col] = ""
			}
		}
	}
	s.noteRemovals("Take out of the Crate and remove:", junk, why)
	if len(junk) > 0 && s.freeCells() == 0 {
		warnings = append(warnings, "No free cell to take things out of the Crate with.")
	}
	// a Grave that is only kept because it is the last one has to leave the Crate
	if toBuild[models.Lich] == 0 && !graveInLair {
		for row := range s.board.Crate {
			for col, id := range s.board.Crate[row] {
				if stationItems[id].id != models.StationGrave {
					continue
				}
				if _, ok := s.put(id); ok {
					s.board.Crate[row][col] = ""
					s.note("Take %s out of the Crate and keep it, it is the last Grave.", itemName(id))
				}
			}
		}
	}
	return warnings
}

// legendaryName is the Legendary made from the station type.
func legendaryName(id models.StationID) string {
	for _, l := range data.Legendaries {
		if data.LegendaryRecipes[l.ID].StationID == id {
			return l.Name
		}
	}
	return string(id)
}

// noteRemovals lists what to remove, grouped by the reason for it.
func (s *boardSim) noteRemovals(prefix string, ids []models.ItemID, why func(models.ItemID) string) {
	var reasons []string
	grouped := make(map[string][]models.ItemID)
	for _, id := range ids {
		reason := why(id)
		if grouped[reason] == nil {
			reasons = append(reasons, reason)
		}
		grouped[reason] = append(grouped[reason], id)
	}
	for _, reason := range reasons {
		s.note("%s %s — %s.", prefix, counted(grouped[reason]), reason)
	}
}

// tidy moves what stays to the top and what gets used up to the bottom, so that
// the free cells are one stretch. It reports whether anything had to move.
func (s *boardSim) tidy(toBuild map[models.LegendaryID]int, order []models.LegendaryID) bool {
	// the later a station type is used, the closer to the corner it goes, and the
	// Crate, which is emptied first, goes next to the free cells
	phase := func(id models.ItemID) int {
		st, ok := stationItems[id]
		if !ok {
			return -1
		}
		return slices.IndexFunc(order, func(l models.LegendaryID) bool {
			return toBuild[l] > 0 && data.LegendaryRecipes[l].StationID == st.id
		})
	}
	// what stays is sorted: the fixtures, then the Legendaries
	rank := func(id models.ItemID) int {
		i := slices.IndexFunc(data.Items, func(item models.Item) bool { return item.ID == id })
		if keptItems[id] {
			return i - len(data.Items)
		}
		return i
	}

	var stays, goes []models.ItemID
	for _, row := range s.board.Cells {
		for _, id := range row {
			switch {
			case id == "":
			case id == data.ItemCrate || phase(id) >= 0:
				goes = append(goes, id)
			default:
				stays = append(stays, id)
			}
		}
	}
	slices.SortStableFunc(stays, func(a, b models.ItemID) int { return rank(a) - rank(b) })
	slices.SortStableFunc(goes, func(a, b models.ItemID) int {
		if byPhase := phase(b) - phase(a); byPhase != 0 {
			return byPhase
		}
		return stationItems[b].level - stationItems[a].level
	})

	var cells [models.BoardRows][models.BoardCols]models.ItemID
	for i, id := range stays {
		cells[i/models.BoardCols][i%models.BoardCols] = id
	}
	for i, id := range goes {
		at := models.BoardRows*models.BoardCols - 1 - i
		cells[at/models.BoardCols][at%models.BoardCols] = id
	}
	if cells == s.board.Cells {
		return false
	}
	s.board.Cells = cells
	text := "Rearrange the Lair as shown, what stays at the top"
	if len(goes) > 0 {
		text += " and what gets used up at the bottom"
	}
	s.note("%s, so that the free cells are in one piece.", text)
	return true
}

// removeSpare frees a cell by giving up a leftover station, the lowest level first.
func (s *boardSim) removeSpare(current models.StationID, max int) bool {
	graves := 0
	for _, row := range s.board.Cells {
		for _, id := range row {
			if stationItems[id].id == models.StationGrave {
				graves++
			}
		}
	}

	best, found := cellRef{}, false
	lowest := 0
	for row := range s.board.Cells {
		for col, id := range s.board.Cells[row] {
			st, ok := stationItems[id]
			switch {
			case !ok,
				st.id == current && st.level == max,
				st.id == models.StationGrave && graves == 1:
				continue
			}
			if !found || st.level < lowest {
				best, found, lowest = cellRef{row, col}, true, st.level
			}
		}
	}
	if !found {
		return false
	}
	s.note("Remove from the Lair: %s — the Lair is too full to make the next Legendary otherwise.", itemName(*s.at(best)))
	*s.at(best) = ""
	return true
}

// emptySkully takes up to n of the given station off the top of Skully and
// removes them, which needs a free cell to take them out to.
func (s *boardSim) emptySkully(id models.StationID, n int, why string) bool {
	item := data.LeveledID(string(id), 1)
	var taken []models.ItemID
	for len(taken) < n && s.skullyTop() == item && s.freeCells() > 0 {
		s.board.Skully = s.board.Skully[:len(s.board.Skully)-1]
		taken = append(taken, item)
	}
	if len(taken) == 0 {
		return false
	}
	s.removed += len(taken)
	s.note("Take out of Skully and remove: %s — %s.", counted(taken), why)
	return true
}

// next makes one Legendary, preferring to reuse what is there, then buying
// directly, and at last giving up leftovers for room.
func (s *boardSim) next(id models.LegendaryID) bool {
	recipe := data.LegendaryRecipes[id]
	full := len(s.board.Skully) >= models.SkullyLimit
	if s.skip[id] > 0 && s.skullyTop() == data.LeveledID(string(recipe.StationID), 1) {
		try := s.clone()
		if full && try.discard[id] {
			try.emptySkully(recipe.StationID, 1, "Skully is full, and you have the runes to do without it")
		}
		if try.makeLegendary(id, false) {
			try.skip[id]--
			*s = try
			return true
		}
	}
	for _, useParts := range []bool{true, false} {
		if try := s.clone(); try.makeLegendary(id, useParts) {
			*s = try
			return true
		}
	}

	cleared := s.clone()
	if full && cleared.emptySkully(recipe.StationID, 1, "Skully is full, and there is no room to build from it") {
		for _, useParts := range []bool{true, false} {
			if try := cleared.clone(); try.makeLegendary(id, useParts) {
				*s = try
				return true
			}
		}
	}
	for cleared.removeSpare(recipe.StationID, recipe.Levels) {
		if try := cleared.clone(); try.makeLegendary(id, false) {
			*s = try
			return true
		}
	}
	return false
}

// buildOrder puts crated stations first (they free the Crate), Soul Stalkers late
// and Liches last, as the last Grave cannot be removed.
func (s *boardSim) buildOrder() []models.LegendaryID {
	rank := func(id models.LegendaryID) int {
		switch id {
		case models.Lich:
			return 3
		case models.SoulStalker:
			return 2
		}
		for level := 1; level <= data.LegendaryRecipes[id].Levels; level++ {
			if _, ok := s.findInCrate(data.LeveledID(string(data.LegendaryRecipes[id].StationID), level)); ok {
				return 0
			}
		}
		return 1
	}
	var order []models.LegendaryID
	for _, l := range data.Legendaries {
		if data.LegendaryRecipes[l.ID].StationID != "" {
			order = append(order, l.ID)
		}
	}
	slices.SortStableFunc(order, func(a, b models.LegendaryID) int { return rank(a) - rank(b) })
	return order
}

func maxLevel(id models.StationID) int {
	for _, recipe := range data.LegendaryRecipes {
		if recipe.StationID == id {
			return recipe.Levels
		}
	}
	return 0
}

// shortcuts are the places where buying directly replaces building from what is
// left over or returned.
type shortcuts struct {
	whole   map[models.StationID]bool   // leftovers of these are removed, not built up
	skip    map[models.LegendaryID]int  // returned stations left in Skully
	discard map[models.LegendaryID]bool // with Skully full, drop one instead of rebuilding
	keep    map[models.LegendaryID]bool // leave the unused returned stations in Skully
}

func (c shortcuts) clone() shortcuts {
	return shortcuts{
		whole: maps.Clone(c.whole), skip: maps.Clone(c.skip),
		discard: maps.Clone(c.discard), keep: maps.Clone(c.keep),
	}
}

// shortcutOrder lists the station Legendaries in the order spare runes go to
// them: the cheapest first, to get the most shortcuts out of them. Those built
// from level 2 stations come last, as a shortcut there saves hardly any work.
func shortcutOrder() (long, short []models.LegendaryID) {
	l1Total := func(id models.LegendaryID) int {
		total := 0
		for _, amount := range data.StationCosts[data.LegendaryRecipes[id].StationID] {
			total += amount
		}
		return total
	}
	for _, l := range data.Legendaries {
		switch recipe := data.LegendaryRecipes[l.ID]; {
		case recipe.StationID == "":
		case recipe.Levels > 2:
			long = append(long, l.ID)
		default:
			short = append(short, l.ID)
		}
	}
	slices.SortStableFunc(long, func(a, b models.LegendaryID) int { return l1Total(a) - l1Total(b) })
	return long, short
}

// PlanRoute works out the steps to get from the board to the planned Legendaries.
// It plans for the fewest runes first, and then takes the shortcuts that save
// work and either cost nothing or are paid for by runes that would be left over.
// Skipping a rebuild is often free: the returned stations pile up in Skully and
// all go into a later one.
func PlanRoute(in RouteInput) *models.Route {
	chosen := shortcuts{
		whole:   map[models.StationID]bool{},
		skip:    map[models.LegendaryID]int{},
		discard: map[models.LegendaryID]bool{},
		keep:    map[models.LegendaryID]bool{},
	}
	best, buys, removed := simulate(in, chosen)
	minimum := best.Cost

	// try keeps a shortcut if it saves work and the runes are there for it
	try := func(candidate shortcuts) {
		route, n, r := simulate(in, candidate)
		if n >= buys || len(route.Warnings) > len(best.Warnings) {
			return
		}
		for rune, cost := range route.Cost {
			if cost > best.Cost[rune] && cost > in.Runes[rune] {
				return
			}
		}
		best, buys, removed, chosen = route, n, r, candidate
	}

	long, short := shortcutOrder()
	for _, group := range [][]models.LegendaryID{long, short} {
		for _, id := range group {
			if !data.LegendaryRecipes[id].ReturnsL1 {
				continue
			}
			// one more than planned, for the one a Mutant uses up
			for _, discard := range []bool{false, true} {
				for n := 1; n <= in.Target[id]+1; n++ {
					candidate := chosen.clone()
					candidate.skip[id], candidate.discard[id] = n, discard
					try(candidate)
				}
			}
		}
		for _, id := range group {
			candidate := chosen.clone()
			candidate.whole[data.LegendaryRecipes[id].StationID] = true
			try(candidate)
		}
	}

	// removing finished stations from Skully is only worth it where the room is
	// needed later, so leave them wherever that makes nothing else worse
	for _, id := range append(long, short...) {
		candidate := chosen.clone()
		candidate.keep[id] = true
		route, n, r := simulate(in, candidate)
		worse := n > buys || len(route.Warnings) > len(best.Warnings)
		for rune, cost := range route.Cost {
			worse = worse || cost > best.Cost[rune]
		}
		if r < removed && !worse {
			best, buys, removed, chosen = route, n, r, candidate
		}
	}

	best.Extra = make(map[models.RuneType]int)
	for rune, cost := range best.Cost {
		if cost > minimum[rune] {
			best.Extra[rune] = cost - minimum[rune]
		}
	}
	return best
}

// simulate plays one route, taking the given shortcuts. It also returns how many
// stations have to be bought, and how many items removed from Skully.
func simulate(in RouteInput, chosen shortcuts) (route *models.Route, buys, removed int) {
	route = &models.Route{
		Start:   in.Board,
		Targets: maps.Clone(in.Target),
		Have:    maps.Clone(in.Have),
		Runes:   maps.Clone(in.Runes),
	}
	route.Start.Skully = slices.Clone(in.Board.Skully)

	s := boardSim{
		board:    route.Start,
		reserved: make(map[cellRef]bool),
		owned:    make(map[models.LegendaryID]int),
		merges:   make(map[models.LegendaryID]int),
		skip:     maps.Clone(chosen.skip),
		discard:  chosen.discard,
		spent:    make(map[models.RuneType]int),
	}
	s.board.Skully = slices.Clone(in.Board.Skully)
	warn := func(format string, args ...any) {
		route.Warnings = append(route.Warnings, fmt.Sprintf(format, args...))
	}

	// what is owned: what the Legendaries tab says, or what is on the board if that is more
	onBoard := make(map[models.LegendaryID]int)
	for _, row := range s.board.Cells {
		for _, id := range row {
			onBoard[models.LegendaryID(id)]++
		}
	}
	for _, l := range data.Legendaries {
		s.owned[l.ID] = max(in.Have[l.ID], onBoard[l.ID])
		if in.Have[l.ID] > onBoard[l.ID] {
			warn("Have says %d × %s, but the board shows %d. Add them, or the free space is wrong.",
				in.Have[l.ID], l.Name, onBoard[l.ID])
		}
	}

	// Mutants use up two other Legendaries, which have to be made on top
	need := maps.Clone(in.Target)
	if need == nil {
		need = make(map[models.LegendaryID]int)
	}
	for _, l := range data.Legendaries {
		recipe := data.LegendaryRecipes[l.ID]
		missing := in.Target[l.ID] - s.owned[l.ID]
		switch {
		case missing <= 0:
		case len(recipe.Requires) > 0:
			s.merges[l.ID] = missing
			for _, req := range recipe.Requires {
				need[req] += missing
			}
		case recipe.StationID == "":
			warn("%s cannot be planned yet. Keep a cell free for it.", l.Name)
		}
	}
	toBuild := make(map[models.LegendaryID]int)
	for id, recipe := range data.LegendaryRecipes {
		if n := need[id] - s.owned[id]; recipe.StationID != "" && n > 0 {
			toBuild[id] = n
		}
	}

	record := func(title string) {
		left := make(map[models.RuneType]int)
		maps.Copy(left, in.Runes)
		for rune, amount := range s.spent {
			left[rune] -= amount
		}
		board := s.board
		board.Skully = slices.Clone(s.board.Skully)
		route.Steps = append(route.Steps, models.RouteStep{
			Title: title, Actions: s.actions, Board: board, Runes: left, Owned: maps.Clone(s.owned),
		})
		s.actions = nil
	}
	record("Start")

	route.Warnings = append(route.Warnings, s.clearBoard(toBuild, chosen.whole)...)
	s.mergeMutants()
	s.dropEmptyCrate()
	if len(s.actions) > 0 {
		record("Clear the Lair")
	}

	order := s.buildOrder()
	if s.tidy(toBuild, order) {
		record("Tidy up the Lair")
		route.Steps[len(route.Steps)-1].Rearranged = true
	}
	// whether any of these still needs a place in Skully
	returnsLater := func(ids []models.LegendaryID) bool {
		return slices.ContainsFunc(ids, func(id models.LegendaryID) bool {
			return toBuild[id] > 0 && data.LegendaryRecipes[id].ReturnsL1
		})
	}
build:
	for phase, id := range order {
		name := itemName(models.ItemID(id))
		for i := range toBuild[id] {
			if !s.next(id) {
				warn("Stuck: no room to make %s %d of %d. It needs two free cells and the Lair has %d.",
					name, i+1, toBuild[id], s.freeCells())
				break build
			}
			// stations nothing will be built from anymore would take up Skully
			if i == toBuild[id]-1 && !chosen.keep[id] && returnsLater(order[phase+1:]) {
				s.emptySkully(data.LegendaryRecipes[id].StationID, models.SkullyLimit,
					fmt.Sprintf("no %s left to make", name))
			}
			record(fmt.Sprintf("Make %s %d of %d", name, i+1, toBuild[id]))
		}
	}

	route.Cost = s.spent
	return route, s.buys, s.removed
}
