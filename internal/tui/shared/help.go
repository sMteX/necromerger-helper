package shared

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// BackToMenuMsg asks the root model to show the main menu again.
type BackToMenuMsg struct{}

// BackToMenu is the command a task returns to leave for the main menu.
func BackToMenu() tea.Msg {
	return BackToMenuMsg{}
}

// RenderHelp lays the help items out under a task's panels, wrapping them to maxWidth.
func RenderHelp(items []string, maxWidth int) string {
	separator := Styles.Help.Render("  ·  ")
	separatorWidth := lipgloss.Width(separator)

	var lines []string
	line, lineWidth := "", 0
	for _, item := range items {
		itemWidth := lipgloss.Width(item)
		if line == "" {
			line, lineWidth = item, itemWidth
		} else if lineWidth+separatorWidth+itemWidth <= maxWidth {
			line += separator + item
			lineWidth += separatorWidth + itemWidth
		} else {
			lines = append(lines, line)
			line, lineWidth = item, itemWidth
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lipgloss.NewStyle().MarginTop(1).Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}
