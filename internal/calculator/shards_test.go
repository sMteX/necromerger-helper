package calculator

import (
	"math"
	"testing"

	"github.com/sMteX/necromerger-helper/internal/data"
	"github.com/sMteX/necromerger-helper/internal/models"
)

func TestCalculateTimeShards(t *testing.T) {
	plan := models.Plan{
		DevourerLevel:   50,
		FeatTiers:       0,
		OtherMultiplier: 1.0,
		GroupBonusCount: 1,
		LegendaryCounts: map[models.LegendaryID]int{
			models.Lich:   1,
			models.Gorgon: 1,
			models.Harpy:  1,
		},
	}

	// Base for level 50 is 750
	// Feats: 1.0
	// Legendaries: 1 + (0.10 + 0.10 + 0.10) + 0.20 (Lessers) = 1.5
	// Total: 750 * 1.5 = 1125
	expected := 1125
	result := CalculateTimeShards(plan)

	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}

	// Test extra group bonus
	plan.GroupBonusCount = 2
	plan.LegendaryCounts = map[models.LegendaryID]int{
		models.Lich:   2,
		models.Gorgon: 2,
		models.Harpy:  2,
	}
	// Legendaries: 1 + (0.10+0.05 + 0.10+0.05 + 0.10+0.05) + 0.20*2 = 1 + 0.45 + 0.40 = 1.85
	// Total: 750 * 1.0 * 1.85 = 1387.5 -> 1387 (using math.Floor)
	expected = 1387
	result = CalculateTimeShards(plan)
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestCalculateExperimentCost(t *testing.T) {
	plan := models.Plan{
		ExperimentLevels: map[models.ExperimentID]int{
			models.ExpSeasoning: 2, // Level 1: 25, Level 2: 250 -> Total: 275
		},
	}

	expected := 275
	result := CalculateExperimentCost(plan)
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}

	plan.ExperimentLevels[models.ExpTaste] = 1 // Level 1: 50
	expected = 275 + 50
	result = CalculateExperimentCost(plan)
	if result != expected {
		t.Errorf("Expected %d, got %d", expected, result)
	}
}

func TestAllLegendariesBonus(t *testing.T) {
	counts := map[models.LegendaryID]int{}
	for _, leg := range data.Legendaries {
		counts[leg.ID] = 1
	}
	plan := models.Plan{GroupBonusCount: 1, LegendaryCounts: counts}

	// Base 1.0 + individual 4.5 + groups 3.0 + one of each 1.0
	if got := CalculateLegendMultiplier(plan); math.Abs(got-9.5) > 1e-9 {
		t.Errorf("Expected 9.5 with one of each, got %v", got)
	}

	plan.DevourerLevel, plan.OtherMultiplier = 100, 1.0
	if got := CalculateTimeShards(plan); got != 142500 {
		t.Errorf("Expected 142500 shards, got %d", got)
	}

	// the Mother's group is not needed for "one of each"; owning it adds 3x0.5 + 1.0
	for _, id := range []models.LegendaryID{models.Singularity, models.Binary, models.Tercet} {
		counts[id] = 0
	}
	if got := CalculateLegendMultiplier(plan); math.Abs(got-7.0) > 1e-9 {
		t.Errorf("Expected 7.0 without the Mother's group, got %v", got)
	}
	for _, id := range []models.LegendaryID{models.Singularity, models.Binary, models.Tercet} {
		counts[id] = 1
	}
	if got := CalculateLegendMultiplier(plan); math.Abs(got-9.5) > 1e-9 {
		t.Errorf("Expected 9.5 with the Mother's group, got %v", got)
	}

	counts[models.SoulStalker] = 0
	// Loses 0.4 individual, 0.6 group 4 and 1.0 one of each
	if got := CalculateLegendMultiplier(plan); math.Abs(got-7.5) > 1e-9 {
		t.Errorf("Expected 7.5 with one missing, got %v", got)
	}
}
