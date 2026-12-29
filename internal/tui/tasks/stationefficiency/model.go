package stationefficiency

import (
	"strconv"

	tea "charm.land/bubbletea/v2"
	"github.com/sMteX/necromerger-helper/internal/calculator"
	"github.com/sMteX/necromerger-helper/internal/models"
	"github.com/sMteX/necromerger-helper/internal/tui/shared"
)

type Model struct {
	shared.TabModel
	windowHeight, windowWidth int

	selectedChampion     models.ChampionID
	manaCap              int
	slimeCap             int
	darknessCap          int
	championSpeedPercent int // to make it easier to fill in directly from the info screen - 185 (%) = 1.85x multiplier

	// production per hour, as shown in game
	manaPerHour     int
	slimePerHour    int
	darknessPerHour int

	extraChestTaps map[models.ChampionID]int // each champion drops its own chest

	result *calculator.ChampionEfficiencyResult
}

func (m *Model) Init() tea.Cmd {
	return nil
}

func (m *Model) recalculate() {
	*m.result = calculator.CalculateChampionEfficiency(calculator.ChampionEfficiencyInput{
		ChampionID:      m.selectedChampion,
		ManaCap:         m.manaCap,
		SlimeCap:        m.slimeCap,
		DarknessCap:     m.darknessCap,
		SpeedPercent:    m.championSpeedPercent,
		ManaPerHour:     m.manaPerHour,
		SlimePerHour:    m.slimePerHour,
		DarknessPerHour: m.darknessPerHour,
		ExtraChestTaps:  m.extraChestTaps[m.selectedChampion],
	})
}

// optionalNumberField is a number that may be left empty, meaning zero.
func optionalNumberField(label string) shared.InputField {
	inRange := shared.InputValidationIntInRange(0, 999_999_999)
	return shared.InputField{
		Label:          label,
		Width:          10,
		CharacterLimit: 9,
		Validate: func(s string) error {
			if s == "" {
				return nil
			}
			return inRange(s)
		},
	}
}

func New() *Model {
	resultPtr := new(calculator.ChampionEfficiencyResult)
	m := &Model{
		selectedChampion:     models.ChampionPeasant,
		championSpeedPercent: 100,
		extraChestTaps:       make(map[models.ChampionID]int),
		result:               resultPtr,
		TabModel:             shared.NewTabModel(int(fieldIndexCount)),
	}
	m.Fields[fieldChampion] = shared.InputField{
		Label: "Champion",
		Options: []string{
			string(models.ChampionPeasant),
			string(models.ChampionKnight),
			string(models.ChampionCleric),
			string(models.ChampionPaladin),
			string(models.ChampionRival),
		},
		Step:           0,
		Width:          7,
		CharacterLimit: 7,
		InitialValue:   string(m.selectedChampion),
	}
	m.Fields[fieldExtraChestTaps] = shared.InputField{
		Label:          "Extra chest taps",
		Step:           1,
		Width:          2,
		CharacterLimit: 2,
		InitialValue:   "0",
		Validate: func(s string) error {
			if s == "" {
				return nil
			}
			return shared.InputValidationIntInRange(0, 99)(s)
		},
	}
	m.Fields[fieldManaCap] = optionalNumberField("Mana cap")
	m.Fields[fieldManaPerHour] = optionalNumberField("Mana /h")
	m.Fields[fieldSlimeCap] = optionalNumberField("Slime cap")
	m.Fields[fieldSlimePerHour] = optionalNumberField("Slime /h")
	m.Fields[fieldDarknessCap] = optionalNumberField("Darkness cap")
	m.Fields[fieldDarknessPerHour] = optionalNumberField("Darkness /h")
	m.Fields[fieldSpeedPercent] = shared.InputField{
		Label:          "Champion Speed %",
		Step:           0,
		Width:          3,
		CharacterLimit: 3,
		InitialValue:   strconv.Itoa(m.championSpeedPercent),
		Validate:       shared.InputValidationIntInRange(100, 999),
	}
	m.InitializeInputs()
	m.recalculate()
	return m
}

type fieldIndex int8

const (
	fieldChampion fieldIndex = iota
	fieldExtraChestTaps
	fieldManaCap
	fieldManaPerHour
	fieldSlimeCap
	fieldSlimePerHour
	fieldDarknessCap
	fieldDarknessPerHour
	fieldSpeedPercent
	fieldIndexCount
)
