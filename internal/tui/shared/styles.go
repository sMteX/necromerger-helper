package shared

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

type colors struct {
	Good, Bad, Dim color.Color

	RuneIce, RunePoison, RuneBlood, RuneMoon, RuneDeath, RuneCosmic color.Color

	Mana, Slime, Darkness color.Color
	Border                color.Color
}
type styles struct {
	MainContainer, SubContainer, Header, Help lipgloss.Style
}

var (
	Colors = colors{
		Good:       lipgloss.Color("#4ADE80"),
		Bad:        lipgloss.Color("#F87171"),
		Dim:        lipgloss.Color("#626262"),
		RuneIce:    lipgloss.Color("#38BDF8"),
		RunePoison: lipgloss.Color("#39FF7A"),
		RuneBlood:  lipgloss.Color("#EF4444"),
		RuneMoon:   lipgloss.Color("#FDE68A"),
		RuneDeath:  lipgloss.Color("#8B2BE2"),
		RuneCosmic: lipgloss.Color("#FF4FD8"),
		Border:     lipgloss.Color("#7D56F4"),
		Mana:       lipgloss.Color("#60A5FA"), // blue
		Slime:      lipgloss.Color("#39FF7A"), // green
		Darkness:   lipgloss.Color("#8B5CF6"), // purple
	}
	Styles = styles{
		MainContainer: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Colors.Border).
			Padding(1, 4),
		Header: lipgloss.NewStyle().
			Bold(true).
			Foreground(Colors.Border).
			MarginBottom(1),
		SubContainer: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Colors.Border).
			Padding(1, 2),
		Help: lipgloss.NewStyle().Foreground(Colors.Dim),
	}
)
