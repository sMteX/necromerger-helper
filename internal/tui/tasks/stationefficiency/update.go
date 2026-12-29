package stationefficiency

import (
	"strconv"

	tea "charm.land/bubbletea/v2"
	"github.com/sMteX/necromerger-helper/internal/models"
	"github.com/sMteX/necromerger-helper/internal/tui/shared"
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.windowWidth = msg.Width
		m.windowHeight = msg.Height
		// bubbletea only sends WindowSizeMsg once, before the user picks a task,
		// so the prestige planner never gets Init() called by the framework.
		// Use the first WindowSizeMsg as the init signal to activate the cursor field.
		if !m.CurrentInput().Focused() {
			return m, m.CurrentInput().Focus()
		}
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case "esc":
			// blurred so that the next WindowSizeMsg focuses it again
			m.CurrentInput().Blur()
			return m, shared.BackToMenu
		default:
			return m.handleKeyPress(msg)
		}
	}
	return m, m.HandleNonKeyMsg(msg)
}

func (m *Model) handleKeyPress(msg tea.KeyPressMsg) (*Model, tea.Cmd) {
	switch msg.String() {
	case "up":
		return m, m.HandleUpKey(int(fieldChampion))
	case "down":
		return m, m.HandleDownKey(int(fieldIndexCount) - 1)
	case "left", "right":
		if newVal, changed := m.HandleStepKeys(msg.String()); changed {
			m.parseFieldValues(fieldIndex(m.Cursor), newVal)
			m.recalculate()
		}
		return m, nil
	}

	cmd, changed := m.HandleInputKeyMsg(msg)
	if changed {
		m.parseFieldValues(fieldIndex(m.Cursor), m.CurrentInput().Value())
		m.recalculate()
	}
	return m, cmd
}

func (m *Model) parseFieldValues(i fieldIndex, value string) {
	switch i {
	case fieldChampion:
		m.selectedChampion = models.ChampionID(value)
		m.Fields[fieldExtraChestTaps].Input.SetValue(strconv.Itoa(m.extraChestTaps[m.selectedChampion]))
	case fieldExtraChestTaps:
		m.extraChestTaps[m.selectedChampion], _ = strconv.Atoi(value)
	// for caps and rates, an empty field parses as zero
	case fieldManaCap:
		m.manaCap, _ = strconv.Atoi(value)
	case fieldManaPerHour:
		m.manaPerHour, _ = strconv.Atoi(value)
	case fieldSlimeCap:
		m.slimeCap, _ = strconv.Atoi(value)
	case fieldSlimePerHour:
		m.slimePerHour, _ = strconv.Atoi(value)
	case fieldDarknessCap:
		m.darknessCap, _ = strconv.Atoi(value)
	case fieldDarknessPerHour:
		m.darknessPerHour, _ = strconv.Atoi(value)
	case fieldSpeedPercent:
		if v, err := strconv.Atoi(value); err == nil {
			m.championSpeedPercent = v
		}
	}
}
