package legendaries

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/sMteX/necromerger-helper/internal/data"
	"github.com/sMteX/necromerger-helper/internal/models"
	"github.com/sMteX/necromerger-helper/internal/tui/shared"
)

// 7 * 8 board = 56
// NecroMerger, Unstable Rift, Store-O, empty space => can't be thrown out => 52 max
const maxLegendaryCount = 52

var (
	nameColumn  = lipgloss.NewStyle().Width(12)
	countColumn = lipgloss.NewStyle().Width(8).AlignHorizontal(lipgloss.Right)
	bonusColumn = lipgloss.NewStyle().Width(8).AlignHorizontal(lipgloss.Right).MarginLeft(1).MarginRight(3)
	arrow       = lipgloss.NewStyle().Render("  →  ")
)

func (m *Model) View() string {
	tableWidth := nameColumn.GetWidth() + 2*(countColumn.GetWidth()+countColumn.GetHorizontalFrameSize()) + lipgloss.Width(arrow) + bonusColumn.GetWidth() + bonusColumn.GetHorizontalFrameSize()

	lines := []string{
		lipgloss.JoinHorizontal(lipgloss.Top,
			nameColumn.Bold(true).Render("Legendary"),
			countColumn.Bold(true).Render("Have  "),
			arrow,
			countColumn.Bold(true).Render("Plan  "),
			bonusColumn.Bold(true).Render("Bonus"),
		),
		m.renderGroupHeading(models.GroupLessers, tableWidth),
		m.renderRow(models.Lich),
		m.renderRow(models.Gorgon),
		m.renderRow(models.Harpy),
		m.renderGroupHeading(models.GroupGreaters, tableWidth),
		m.renderRow(models.Reaper),
		m.renderRow(models.Cyclops),
		m.renderRow(models.Archdemon),
		m.renderGroupHeading(models.GroupMutants, tableWidth),
		m.renderRow(models.TheCursed),
		m.renderRow(models.TheColossus),
		m.renderRow(models.TheInfernal),
		m.renderGroupHeading(models.GroupAliens, tableWidth),
		m.renderRow(models.RoboChicken),
		m.renderRow(models.ShieldBot),
		m.renderRow(models.SoulStalker),
		m.renderAllLegendariesRow(tableWidth),
		m.renderGroupHeading(models.GroupMothers, tableWidth),
		m.renderRow(models.Singularity),
		m.renderRow(models.Binary),
		m.renderRow(models.Tercet),
		m.renderTotalRow(),
	}
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

func (m *Model) renderGroupHeading(group models.LegendaryGroup, tableWidth int) string {
	groupHeading := lipgloss.NewStyle().Foreground(shared.Colors.Good).MarginTop(1)
	return groupHeading.Render(groupHeadingText(data.LegendaryGroupNames[group], shared.FormatPercentageBonus(m.result.LegendaryGroupBonuses[group]), tableWidth))
}

func (m *Model) renderAllLegendariesRow(tableWidth int) string {
	style := lipgloss.NewStyle().Foreground(shared.Colors.Good).MarginTop(1)
	return style.Render(groupHeadingText("One of each", shared.FormatPercentageBonus(m.result.AllLegendariesBonus), tableWidth))
}

var legendaryToFieldInputs = map[models.LegendaryID][2]fieldIndex{
	models.Lich:        {fieldLichHave, fieldLichPlan},
	models.Gorgon:      {fieldGorgonHave, fieldGorgonPlan},
	models.Harpy:       {fieldHarpyHave, fieldHarpyPlan},
	models.Reaper:      {fieldReaperHave, fieldReaperPlan},
	models.Cyclops:     {fieldCyclopsHave, fieldCyclopsPlan},
	models.Archdemon:   {fieldArchdemonHave, fieldArchdemonPlan},
	models.TheCursed:   {fieldTheCursedHave, fieldTheCursedPlan},
	models.TheColossus: {fieldTheColossusHave, fieldTheColossusPlan},
	models.TheInfernal: {fieldTheInfernalHave, fieldTheInfernalPlan},
	models.RoboChicken: {fieldRoboChickenHave, fieldRoboChickenPlan},
	models.ShieldBot:   {fieldShieldBotHave, fieldShieldBotPlan},
	models.SoulStalker: {fieldSoulStalkerHave, fieldSoulStalkerPlan},
	models.Singularity: {fieldSingularityHave, fieldSingularityPlan},
	models.Binary:      {fieldBinaryHave, fieldBinaryPlan},
	models.Tercet:      {fieldTercetHave, fieldTercetPlan},
}

func (m *Model) renderRow(legendary models.LegendaryID) string {
	fieldIndexes := legendaryToFieldInputs[legendary]

	haveColumn := func() lipgloss.Style {
		if m.PossessedLegendaries[legendary] >= m.LegendaryCounts[legendary] {
			return countColumn.Foreground(shared.Colors.Good)
		}
		return countColumn.Foreground(shared.Colors.Bad)
	}()

	haveField, planField := m.Fields[fieldIndexes[0]], m.Fields[fieldIndexes[1]]
	haveFieldText, planFieldText := "", ""
	haveFocused := m.Cursor == int(fieldIndexes[0])
	planFocused := m.Cursor == int(fieldIndexes[1])
	// have field text
	if haveFocused {
		haveFieldText = haveColumn.Render(shared.PadLeft("< "+haveField.Input.Value()+" >", haveColumn.GetWidth()))
	} else {
		haveFieldText = haveColumn.Render(shared.PadLeft(haveField.Input.Value()+"  ", haveColumn.GetWidth()))
	}
	// plan field text
	if planFocused {
		planFieldText = countColumn.Render(shared.PadLeft("< "+planField.Input.Value()+" >", countColumn.GetWidth()))
	} else {
		planFieldText = countColumn.Render(shared.PadLeft(planField.Input.Value()+"  ", countColumn.GetWidth()))
	}

	l := data.LegendariesById[legendary]
	return nameColumn.Render(l.Name) +
		haveFieldText +
		arrow +
		planFieldText +
		bonusColumn.Render(shared.FormatPercentageBonus(m.result.LegendaryBonuses[legendary]))
}

func groupHeadingText(name, bonus string, width int) string {
	// e.g. "── Mutants ─────────────────── +80% ──"
	// 2 dashes on each side fixed
	// padding 1 space around each text
	innerFillLength := width - 2*2 - 2*2 - lipgloss.Width(name) - lipgloss.Width(bonus)
	return fmt.Sprintf("── %s %s %s ──", name, strings.Repeat("─", innerFillLength), bonus)
}

func (m *Model) totalLegendaryCount() int {
	total := 0
	for _, c := range m.LegendaryCounts {
		total += c
	}
	return total
}
func (m *Model) renderTotalRow() string {
	total := m.totalLegendaryCount()
	margin := nameColumn.GetWidth() + countColumn.GetWidth()
	color := shared.Colors.Good
	if total > maxLegendaryCount {
		color = shared.Colors.Bad
	}
	return lipgloss.NewStyle().
		MarginLeft(margin).
		AlignHorizontal(lipgloss.Right).
		Foreground(color).
		// arrow can't be in the margin because the text goes into its column too
		Width(lipgloss.Width(arrow) + countColumn.GetWidth()).
		Render(fmt.Sprintf("Total: %d  ", total))
}

func (m *Model) GetHelpItems() []string {
	return []string{
		shared.Styles.Help.Render("↑ / ↓  change legendary"),
		shared.Styles.Help.Render("Tab / Shift+Tab  change have/planned"),
		shared.Styles.Help.Render("← / →  change value"),
	}
}
