package board

import (
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/sMteX/necromerger-helper/internal/calculator"
	"github.com/sMteX/necromerger-helper/internal/models"
	"github.com/sMteX/necromerger-helper/internal/tui/shared"
)

// Route is the generated route, nil if there is none.
func (m *Model) Route() *models.Route {
	return m.route
}

// generate makes a new route from the current layout and shows it. Replacing a
// route with steps marked as done takes a second press.
func (m *Model) generate(ctx Context) bool {
	if m.route != nil && doneSteps(m.route) > 0 && !m.confirmReplace {
		m.confirmReplace = true
		return false
	}
	m.confirmReplace = false
	m.route = calculator.PlanRoute(calculator.RouteInput{
		Board: m.State(), Target: ctx.Target, Have: ctx.Have, Runes: ctx.Runes,
	})
	m.showSteps, m.step = true, 0
	return true
}

// outdated reports whether the layout or the planned Legendaries are no longer
// what the route was made from. Owned Legendaries and runes change while following it.
func (m *Model) outdated(ctx Context) bool {
	sameStart := m.state.Cells == m.route.Start.Cells && m.state.Crate == m.route.Start.Crate &&
		slices.Equal(m.state.Skully, m.route.Start.Skully)
	planned := func(targets map[models.LegendaryID]int) map[models.LegendaryID]int {
		result := maps.Clone(targets)
		maps.DeleteFunc(result, func(_ models.LegendaryID, n int) bool { return n == 0 })
		return result
	}
	a, b := planned(ctx.Target), planned(m.route.Targets)
	return !sameStart || (len(a)+len(b) > 0 && !reflect.DeepEqual(a, b))
}

func doneSteps(route *models.Route) int {
	n := 0
	for _, step := range route.Steps {
		if step.Done {
			n++
		}
	}
	return n
}

// firstOpenStep is where to continue: the first step after the start not done yet.
func firstOpenStep(route *models.Route) int {
	for i := 1; i < len(route.Steps); i++ {
		if !route.Steps[i].Done {
			return i
		}
	}
	return 0
}

// cloneRoute copies what the tab changes, so that a loaded plan stays untouched.
func cloneRoute(route *models.Route) *models.Route {
	if route == nil {
		return nil
	}
	clone := *route
	clone.Steps = slices.Clone(route.Steps)
	return &clone
}

func (m *Model) handleStepKey(key tea.KeyPressMsg, ctx Context) bool {
	last := len(m.route.Steps) - 1
	toggle := func() bool {
		// the first entry is the starting position, there is nothing to do
		if m.step == 0 {
			return false
		}
		m.route.Steps[m.step].Done = !m.route.Steps[m.step].Done
		return true
	}

	switch key.String() {
	case "left":
		m.step = max(m.step-1, 0)
	case "right":
		m.step = min(m.step+1, last)
	case "home":
		m.step = 0
	case "end":
		m.step = last
	case "space":
		return toggle()
	case "enter":
		changed := m.step > 0 && !m.route.Steps[m.step].Done && toggle()
		m.step = min(m.step+1, last)
		return changed
	case "v":
		m.showSteps = false
	case "g":
		return m.generate(ctx)
	}
	return false
}

// highlighted draws one cell of a step, marking what changed since the step before.
func highlighted(before, after models.ItemID) string {
	switch {
	case before == after:
		return renderItem(after, false)
	case after == "":
		return lipgloss.NewStyle().Width(cellWidth).PaddingLeft(1).Render(
			dimStyle.Strikethrough(true).Render(itemLabel(before)))
	}
	return renderItem(after, true)
}

func (m *Model) stepView(ctx Context) string {
	step := m.route.Steps[m.step]
	previous := step
	previousBoard := m.route.Start
	if m.step > 0 {
		previous = m.route.Steps[m.step-1]
		previousBoard = previous.Board
	}

	// marking every moved item as changed would only be noise
	if step.Rearranged {
		previousBoard = step.Board
	}

	title := titleStyle.Render(step.Title)
	if m.step > 0 {
		mark := dimStyle.Render("○ not done")
		if step.Done {
			mark = lipgloss.NewStyle().Foreground(shared.Colors.Good).Render("✓ done")
		}
		title = fmt.Sprintf("Step %d of %d  ·  %s   %s", m.step, len(m.route.Steps)-1, title, mark)
	}
	title += dimStyle.Render(fmt.Sprintf("   (%d done)", doneSteps(m.route)))
	lines := []string{title}
	if m.step == 0 {
		lines = append(lines, renderRunes(step.Runes)...)
	} else {
		rows := renderRunes(previous.Runes, step.Runes)
		lines = append(lines, "Before  "+rows[0], "After   "+rows[1])
	}

	var warning string
	switch {
	case m.confirmReplace:
		warning = "Press g again to replace these steps. The done marks will be lost."
	case m.outdated(ctx):
		warning = "The layout or the planned Legendaries have changed since. Press g to redo the steps."
	}
	lines = append(lines, lipgloss.NewStyle().Foreground(shared.Colors.RuneMoon).Render(warning))

	lair := renderGrid(models.BoardRows, models.BoardCols, func(r, c int) string {
		return highlighted(previousBoard.Cells[r][c], step.Board.Cells[r][c])
	})
	crate := renderGrid(models.CrateSize, models.CrateSize, func(r, c int) string {
		return highlighted(previousBoard.Crate[r][c], step.Board.Crate[r][c])
	})
	columns := m.columns(
		renderChecklist(Context{Have: step.Owned, Target: m.route.Targets}),
		lair,
		renderContainers(step.Board, crate),
	)

	return lipgloss.JoinVertical(lipgloss.Left,
		append(lines, columns, m.instructions(lipgloss.Width(columns)))...)
}

// instructions lists what to do in the current step, or sums the route up at the start.
func (m *Model) instructions(width int) string {
	var lines []string
	if m.step == 0 {
		lines = append(lines, titleStyle.Render("Summary"))
		lines = append(lines, "Runes needed: "+runeList(m.route.Cost))
		missing := make(map[models.RuneType]int)
		for rune, cost := range m.route.Cost {
			missing[rune] = max(0, cost-m.route.Runes[rune])
		}
		if list := runeList(missing); list != "none" {
			lines = append(lines, lipgloss.NewStyle().Foreground(shared.Colors.Bad).Render("Short by:")+" "+list)
		}
		left := make(map[models.RuneType]int)
		for rune, have := range m.route.Runes {
			left[rune] = max(0, have-m.route.Cost[rune])
		}
		lines = append(lines, "Left over: "+runeList(left))
		if list := runeList(m.route.Extra); list != "none" {
			lines = append(lines, "Of the needed runes, "+list+" are spare ones spent to skip rebuilding.")
		}
		if len(m.route.Steps) == 1 && len(m.route.Warnings) == 0 {
			lines = append(lines, "Nothing to do. Plan more Legendaries on the Legendaries tab.")
		}
		for _, warning := range m.route.Warnings {
			lines = append(lines, "! "+warning)
		}
	} else {
		label := titleStyle.Render("Next:")
		for i, action := range m.route.Steps[m.step].Actions {
			lines = append(lines, fmt.Sprintf("%s  %d. %s", label, i+1, action))
			label = "     "
		}
		// a route that got stuck says why on its last step
		if n := len(m.route.Warnings); n > 0 && m.step == len(m.route.Steps)-1 {
			lines = append(lines, "! "+m.route.Warnings[n-1])
		}
	}
	return lipgloss.NewStyle().Width(width).Render(colorRunes(strings.Join(lines, "\n")))
}

var runeAmount = regexp.MustCompile(`\d+ (Ice|Poison|Blood|Moon|Death|Cosmic)\b`)

// colorRunes gives every rune amount in the text the color of its rune.
func colorRunes(text string) string {
	return runeAmount.ReplaceAllStringFunc(text, func(match string) string {
		_, name, _ := strings.Cut(match, " ")
		i := slices.IndexFunc(runeTypes, func(r runeType) bool { return string(r.id) == name })
		return lipgloss.NewStyle().Foreground(runeTypes[i].color).Render(match)
	})
}

// runeList is e.g. "420 Ice, 40 Death", or "none".
func runeList(runes map[models.RuneType]int) string {
	var parts []string
	for _, r := range runeTypes {
		if runes[r.id] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", runes[r.id], r.id))
		}
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

func (m *Model) stepHelpItems() []string {
	return []string{
		shared.Styles.Help.Render("← / →  step"),
		shared.Styles.Help.Render("home / end  first/last"),
		shared.Styles.Help.Render("space  done/not done"),
		shared.Styles.Help.Render("enter  done, next"),
		shared.Styles.Help.Render("v  edit layout"),
		shared.Styles.Help.Render("g  redo steps"),
	}
}
