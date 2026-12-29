package stationefficiency

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/sMteX/necromerger-helper/internal/calculator"
	"github.com/sMteX/necromerger-helper/internal/models"
	"github.com/sMteX/necromerger-helper/internal/tui/shared"
)

func (m *Model) View() tea.View {
	fw, fh := shared.Styles.MainContainer.GetFrameSize()

	// elements with more or less fixed size - will be subtracted from the available space to figure out the main content
	header := shared.Styles.Header.Render("Station efficiency")

	help := shared.RenderHelp([]string{
		shared.Styles.Help.Render("↑ / ↓  change field"),
		shared.Styles.Help.Render("← / →  change champion / chest taps"),
		lipgloss.NewStyle().Foreground(shared.Colors.Good).Render("green") + shared.Styles.Help.Render(" level = hacked"),
		shared.Styles.Help.Render("esc  main menu"),
		shared.Styles.Help.Render("q / ctrl+c  exit"),
	}, m.windowWidth-fw)
	mainContentHeight := m.windowHeight - lipgloss.Height(header) - lipgloss.Height(help) - fh
	// empirically chosen
	inputPanelWidth := 38

	content := lipgloss.JoinVertical(lipgloss.Left,
		header,
		lipgloss.JoinHorizontal(lipgloss.Top,
			m.renderInputPanel(inputPanelWidth, mainContentHeight), // 35 = min width, 16 = min height
			// TODO: min main content size
			m.renderOutputs(m.windowWidth-fw-inputPanelWidth, mainContentHeight),
		),
		help,
	)
	content = shared.Styles.MainContainer.
		Width(m.windowWidth).
		Height(m.windowHeight).
		Render(content)

	return tea.View{
		Content:   content,
		AltScreen: true,
	}
}

func (m *Model) renderInputPanel(summaryWidth, summaryHeight int) string {
	return shared.Styles.SubContainer.
		Width(summaryWidth).
		Height(summaryHeight).
		Render(lipgloss.JoinVertical(lipgloss.Left,
			m.renderInput(fieldChampion),
			m.renderInput(fieldExtraChestTaps),
			m.renderInput(fieldManaCap),
			m.renderInput(fieldManaPerHour),
			m.renderInput(fieldSlimeCap),
			m.renderInput(fieldSlimePerHour),
			m.renderInput(fieldDarknessCap),
			m.renderInput(fieldDarknessPerHour),
			m.renderInput(fieldSpeedPercent),
		))
}

func (m *Model) renderInput(i fieldIndex) string {
	labelStyle := lipgloss.NewStyle().Width(20)
	valueStyle := lipgloss.NewStyle().Width(15)

	field := m.Fields[i]
	// the focused field is highlighted instead of using its resource color
	if resource, ok := fieldResources[i]; ok {
		labelStyle = labelStyle.Foreground(resourceToColorMap[resource])
	}
	if m.Cursor == int(i) {
		if field.Step > 0 || len(field.Options) > 0 {
			return labelStyle.Foreground(shared.Colors.Good).Render(field.Label) + valueStyle.Foreground(shared.Colors.Good).AlignHorizontal(lipgloss.Left).Render(shared.PadRight("< "+field.Input.Value()+" >", valueStyle.GetWidth()))
		}
		return labelStyle.Foreground(shared.Colors.Good).Render(field.Label) + "  " + field.Input.View()
	}
	return labelStyle.Render(field.Label) + valueStyle.Render(shared.PadRight("  "+field.Input.Value(), valueStyle.GetWidth()))
}

var resourceToColorMap = map[models.ResourceType]color.Color{
	models.ResourceMana:     shared.Colors.Mana,
	models.ResourceSlime:    shared.Colors.Slime,
	models.ResourceDarkness: shared.Colors.Darkness,
}

var fieldResources = map[fieldIndex]models.ResourceType{
	fieldManaCap:         models.ResourceMana,
	fieldManaPerHour:     models.ResourceMana,
	fieldSlimeCap:        models.ResourceSlime,
	fieldSlimePerHour:    models.ResourceSlime,
	fieldDarknessCap:     models.ResourceDarkness,
	fieldDarknessPerHour: models.ResourceDarkness,
}

var (
	levelColumn   = lipgloss.NewStyle().Width(5).AlignHorizontal(lipgloss.Right).MarginRight(1)
	stationColumn = lipgloss.NewStyle().Width(17)
	numberColumn  = lipgloss.NewStyle().Width(10).AlignHorizontal(lipgloss.Right)
)

func (m *Model) renderOutputs(maxWidth, maxHeight int) string {
	lines := []string{}
	if m.result != nil && len(m.result.Stations) > 0 {
		lines = append(lines, lipgloss.NewStyle().Bold(true).Render(
			levelColumn.Render("Lvl")+stationColumn.Render("Station")+
				numberColumn.Render("Per bar")+numberColumn.Render("Refill")+numberColumn.Render("Per hour")+
				numberColumn.Render("Runes/bar")+numberColumn.Render("Runes/h"),
		))
		for i, station := range m.result.Stations {
			// don't really care that far back, maybe not even past top 5
			if i > 10 {
				break
			}
			lines = append(lines, renderStation(station)+
				numberColumn.Render(formatCount(station.ExpectedSummons))+
				numberColumn.Render(formatHours(station.RefillHours))+
				numberColumn.Render(formatCount(station.SummonsPerHour))+
				numberColumn.Render(formatCount(station.ExpectedRunes))+
				numberColumn.Render(formatCount(station.RunesPerHour)))
		}
	}
	if len(lines) == 0 {
		lines = append(lines, m.renderEmptyHint())
	}
	return shared.Styles.SubContainer.Width(maxWidth).Height(maxHeight).Render(
		lipgloss.JoinVertical(lipgloss.Left, lines...),
	)
}

// renderStation renders the level (green if hacked) and the name of a station.
func renderStation(station calculator.StationEfficiencyResult) string {
	levelColor := shared.Colors.Bad
	if station.Hacked {
		levelColor = shared.Colors.Good
	}
	return levelColumn.Foreground(levelColor).Render(fmt.Sprintf("L%d", station.Level)) +
		stationColumn.Foreground(resourceToColorMap[station.Resource]).Render(station.StationName)
}

func formatCount(v float64) string {
	if v == 0 {
		return "-"
	}
	return fmt.Sprintf("%.2f", v)
}

// formatHours renders a duration given in hours as e.g. "45m" or "3h 05m".
func formatHours(hours float64) string {
	if hours == 0 {
		return "-"
	}
	minutes := int(math.Ceil(hours * 60))
	if minutes < 60 {
		return fmt.Sprintf("%dm", minutes)
	}
	return fmt.Sprintf("%dh %02dm", minutes/60, minutes%60)
}

// renderEmptyHint says which resources are needed before there is anything to rank.
func (m *Model) renderEmptyHint() string {
	var names []string
	for _, r := range calculator.RelevantResources(m.selectedChampion) {
		name := strings.ToUpper(string(r[:1])) + string(r[1:])
		names = append(names, lipgloss.NewStyle().Foreground(resourceToColorMap[r]).Render(name))
	}
	list := names[len(names)-1]
	if len(names) > 1 {
		list = strings.Join(names[:len(names)-1], ", ") + " or " + list
	}
	return fmt.Sprintf("Enter your %s cap or production to see results for the %s.", list, m.selectedChampion)
}
