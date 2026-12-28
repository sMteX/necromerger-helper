package prestigeplan

import (
	"fmt"
	"math"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/sMteX/necromerger-helper/internal/tui/shared"
	"github.com/sMteX/necromerger-helper/internal/tui/tasks/prestigeplan/tabs/board"
)

func (m *Model) View() tea.View {
	fw, fh := shared.Styles.MainContainer.GetFrameSize()

	// elements with more or less fixed size - will be subtracted from the available space to figure out the main content
	header := shared.Styles.Header.Render(m.headerText())
	tabSelector := m.renderTabSelector()
	help := m.renderHelp()

	totalHeight := lipgloss.Height(header) + lipgloss.Height(tabSelector) + lipgloss.Height(help)
	mainContentHeight := m.windowHeight - totalHeight - fh
	// empirically chosen
	summaryWidth := 35

	var body string
	if m.selectedTab == planTabBoard {
		// the board needs the whole width, and does not change the shard summary
		body = m.renderMainContent(m.windowWidth-fw, mainContentHeight)
	} else {
		body = lipgloss.JoinHorizontal(lipgloss.Top,
			m.renderSummary(summaryWidth, mainContentHeight), // 35 = min width, 16 = min height
			// TODO: min main content size
			m.renderMainContent(m.windowWidth-fw-summaryWidth, mainContentHeight),
		)
	}

	content := lipgloss.JoinVertical(lipgloss.Left,
		header,
		tabSelector,
		body,
		// TODO: help, dynamic sizing, min terminal size
		help,
	)
	content = shared.Styles.MainContainer.
		Width(m.windowWidth).
		Height(m.windowHeight).
		Render(content)

	if m.menu != nil {
		// Render the modal overlay centered over the full terminal area.
		// lipgloss v2 has no whitespace-background option, so the underlying
		// content shows through around the modal box.
		content = lipgloss.Place(
			m.windowWidth, m.windowHeight,
			lipgloss.Center, lipgloss.Center,
			m.menu.View(),
		)
	}

	return tea.View{
		Content:   content,
		AltScreen: true,
	}
}

func (m *Model) headerText() string {
	dimStyle := lipgloss.NewStyle().Foreground(shared.Colors.Dim)
	var namePart string
	if m.planName == "" {
		// No plan has been named yet — show a dim placeholder instead of nothing.
		namePart = dimStyle.Render("unnamed plan")
	} else {
		namePart = m.planName
		if m.planDirty {
			// Asterisk signals unsaved changes, same convention as most editors.
			namePart += " *"
		}
	}
	header := "Prestige planner  ·  " + namePart
	if m.saveStatus != "" {
		// Short-lived toast (e.g. "Saved") appended after the name.
		header += "  " + dimStyle.Render(m.saveStatus)
	}
	return header
}

func (m *Model) renderTabSelector() string {
	choiceStyle := lipgloss.NewStyle().PaddingRight(3)
	choiceSelectedStyle := choiceStyle.Bold(true).Foreground(shared.Colors.Good)
	choices := []string{
		"[F1] Base",
		"[F2] Legendaries",
		"[F3] Runes",
		"[F4] Experiments",
		"[F5] Endgame",
	}
	for i := range len(choices) {
		if int(m.selectedTab) == i {
			choices[i] = choiceSelectedStyle.Render(choices[i])
		} else {
			choices[i] = choiceStyle.Render(choices[i])
		}
	}
	return lipgloss.NewStyle().MarginBottom(1).Render(lipgloss.JoinHorizontal(lipgloss.Top, choices...))
}

func (m *Model) renderSummary(summaryWidth, summaryHeight int) string {
	fw := shared.Styles.SubContainer.GetHorizontalFrameSize()
	const valueWidth = 14
	var lines []string
	valueStyle := lipgloss.NewStyle().Width(valueWidth).AlignHorizontal(lipgloss.Right)
	labelStyle := lipgloss.NewStyle().Width(summaryWidth - fw - valueWidth - 1)
	lines = append(lines, shared.Styles.Header.Render("Time Shard Summary"))

	values := [][]string{
		{"Base", shared.FormatNumberLong(m.result.BaseShards)},
		{"Leftovers", shared.FormatNumberLong(m.result.LeftoverShards)},
		{"× Feats", fmt.Sprintf("+%.0f%%", math.Round(m.result.FeatMultiplier*100))},
		{"× Leggos", fmt.Sprintf("+%.0f%%", math.Round(m.result.LegendMultiplier*100))},
		{"× Others", fmt.Sprintf("+%.0f%%", math.Round(m.result.OtherMultiplier*100))},
	}
	for _, v := range values {
		lines = append(lines, lipgloss.JoinHorizontal(lipgloss.Top, labelStyle.Render(v[0]), valueStyle.Render(v[1])))
	}
	netStyle := func() lipgloss.Style {
		if m.result.NetShards > 0 {
			return valueStyle.Foreground(shared.Colors.Good)
		}
		return valueStyle.Foreground(shared.Colors.Bad)
	}()
	lines = append(lines,
		strings.Repeat("─", summaryWidth-fw-1),
		lipgloss.JoinHorizontal(lipgloss.Top,
			labelStyle.Render("Total"),
			valueStyle.Render(shared.FormatNumberLong(m.result.TotalShards)),
		),
		lipgloss.JoinHorizontal(lipgloss.Top,
			labelStyle.Foreground(shared.Colors.Bad).Render("Spent"),
			valueStyle.Foreground(shared.Colors.Bad).Render(shared.FormatNumberLong(-m.result.ExperimentCost)),
		),
		strings.Repeat("─", summaryWidth-fw-1),
		lipgloss.JoinHorizontal(lipgloss.Top,
			labelStyle.Render("Net"),
			netStyle.Render(shared.FormatNumberLong(m.result.NetShards)),
		),
	)
	if m.planNotes != "" {
		// Notes are appended below the shard summary with a separator line,
		// rendered dim so they don't compete visually with the numbers above.
		noteStyle := lipgloss.NewStyle().
			Width(summaryWidth - fw - 1).
			Foreground(shared.Colors.Dim)
		lines = append(lines,
			strings.Repeat("─", summaryWidth-fw-1),
			noteStyle.Render(m.planNotes),
		)
	}
	return shared.Styles.SubContainer.
		Width(summaryWidth).
		Height(summaryHeight).
		Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

func (m *Model) renderMainContent(maxWidth, maxHeight int) string {
	var content string
	switch m.selectedTab {
	case planTabBase:
		content = m.baseTab.View()
	case planTabLegendaries:
		content = m.legendariesTab.View()
	case planTabRunes:
		content = m.runesTab.View()
	case planTabExperiments:
		content = m.experimentsTab.View()
	case planTabBoard:
		content = m.boardTab.View(board.Context{
			Runes:  m.runesTab.PossessedRunes,
			Have:   m.legendariesTab.PossessedLegendaries,
			Target: m.legendariesTab.LegendaryCounts,
		})
	default:
		content = "Main content placeholder"
	}
	return shared.Styles.SubContainer.Width(maxWidth).Height(maxHeight).Render(content)
}

func (m *Model) renderHelp() string {
	maxWidth := m.windowWidth - shared.Styles.MainContainer.GetHorizontalFrameSize()

	var units []string
	switch m.selectedTab {
	case planTabBase:
		units = m.baseTab.GetHelpItems()
	case planTabLegendaries:
		units = m.legendariesTab.GetHelpItems()
	case planTabRunes:
		units = m.runesTab.GetHelpItems()
	case planTabExperiments:
		units = m.experimentsTab.GetHelpItems()
	case planTabBoard:
		units = m.boardTab.GetHelpItems()
		if m.boardTab.Capturing() {
			// the global keys are inactive while picking an item
			return shared.RenderHelp(units, maxWidth)
		}
	}

	units = append(units,
		shared.Styles.Help.Render("F1 - F5  switch tab"),
		shared.Styles.Help.Render("x  plan menu"),
		shared.Styles.Help.Render("ctrl+s  quick save"),
		shared.Styles.Help.Render("esc  main menu"),
		shared.Styles.Help.Render("q / ctrl+c  exit"),
	)

	return shared.RenderHelp(units, maxWidth)
}
