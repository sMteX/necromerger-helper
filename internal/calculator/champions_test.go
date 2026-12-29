package calculator

import (
	"math"
	"testing"

	"github.com/sMteX/necromerger-helper/internal/models"
)

func TestChampionEfficiencyPerHour(t *testing.T) {
	result := CalculateChampionEfficiency(ChampionEfficiencyInput{
		ChampionID:   models.ChampionRival,
		SpeedPercent: 100,
		SlimeCap:     125_000,
		SlimePerHour: 250_000,
	})
	if len(result.Stations) == 0 {
		t.Fatal("Expected Fridge results")
	}

	// best is the hacked L5 Fridge: 100 taps an hour, 0.7 * 987.5 points each, out of 100 000
	best := result.Stations[0]
	if math.Abs(best.SummonsPerHour-0.69125) > 1e-9 {
		t.Errorf("Expected 0.69125 per hour, got %v", best.SummonsPerHour)
	}
	if best.RefillHours != 0.5 {
		t.Errorf("Expected a refill in 0.5 hours, got %v", best.RefillHours)
	}
}

func TestChampionEfficiencyChestRunes(t *testing.T) {
	result := CalculateChampionEfficiency(ChampionEfficiencyInput{
		ChampionID:     models.ChampionRival,
		SpeedPercent:   100,
		SlimePerHour:   250_000,
		ExtraChestTaps: 3,
	})

	// hacked L5 Fridge: 0.69125 summons an hour, 8 taps of 2.6 Death each
	for _, s := range result.Stations {
		if s.StationName == "Fridge" && s.Hacked {
			if math.Abs(s.RunesPerHour-0.69125*20.8) > 1e-9 {
				t.Errorf("Expected %v runes per hour, got %v", 0.69125*20.8, s.RunesPerHour)
			}
			return
		}
	}
	t.Fatal("Expected a hacked Fridge result")
}
