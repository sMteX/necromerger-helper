package calculator

import (
	"math"

	"github.com/sMteX/necromerger-helper/internal/data"
	"github.com/sMteX/necromerger-helper/internal/models"
)

type PrestigePlanResult struct {
	BaseShards     int
	LeftoverShards int
	TotalShards    int
	ExperimentCost int
	NetShards      int

	FeatMultiplier   float64
	LegendMultiplier float64
	OtherMultiplier  float64

	LegendaryBonuses      map[models.LegendaryID]float64
	LegendaryGroupBonuses map[models.LegendaryGroup]float64
	AllLegendariesBonus   float64

	RuneTotal  models.RuneCosts
	RuneNeeded models.RuneCosts
}

func Calculate(plan models.Plan) PrestigePlanResult {
	baseShards := data.DevourerBaseShards[plan.DevourerLevel]
	featMultiplier := 1.0 + float64(plan.FeatTiers)*0.10
	legMultiplier, legBonuses, groupBonuses := calculateLegendBreakdown(plan)

	totalShards := floorShards(float64(baseShards)*featMultiplier*legMultiplier*plan.OtherMultiplier) + plan.LeftoverShards
	expCost := CalculateExperimentCost(plan)
	runeTotal, runeNeeded := CalculateTotalRunes(plan)

	return PrestigePlanResult{
		BaseShards:            baseShards,
		LeftoverShards:        plan.LeftoverShards,
		FeatMultiplier:        featMultiplier,
		LegendMultiplier:      legMultiplier,
		OtherMultiplier:       plan.OtherMultiplier,
		TotalShards:           totalShards,
		ExperimentCost:        expCost,
		NetShards:             totalShards - expCost,
		LegendaryBonuses:      legBonuses,
		LegendaryGroupBonuses: groupBonuses,
		AllLegendariesBonus:   allLegendariesBonus(plan),
		RuneTotal:             runeTotal,
		RuneNeeded:            runeNeeded,
	}
}

func CalculateTimeShards(plan models.Plan) int {
	base := data.DevourerBaseShards[plan.DevourerLevel]
	if base == 0 {
		return 0
	}
	featMultiplier := 1.0 + (float64(plan.FeatTiers) * 0.10)
	legMultiplier := CalculateLegendMultiplier(plan)
	total := float64(base) * featMultiplier * legMultiplier * plan.OtherMultiplier
	return floorShards(total) + plan.LeftoverShards
}

// floorShards rounds down, tolerating float error such as 104999.99999999999.
func floorShards(v float64) int {
	return int(math.Floor(v + 1e-6))
}

func CalculateLegendMultiplier(plan models.Plan) float64 {
	multiplier, _, _ := calculateLegendBreakdown(plan)
	return multiplier
}

func calculateLegendBreakdown(plan models.Plan) (multiplier float64, legBonuses map[models.LegendaryID]float64, groupBonuses map[models.LegendaryGroup]float64) {
	legBonuses = make(map[models.LegendaryID]float64)
	groupBonuses = make(map[models.LegendaryGroup]float64)

	totalBonus := 0.0
	groupMinCounts := make(map[models.LegendaryGroup]int)
	for _, g := range []models.LegendaryGroup{models.GroupLessers, models.GroupGreaters, models.GroupMutants, models.GroupAliens, models.GroupMothers} {
		groupMinCounts[g] = math.MaxInt32
	}

	for _, leg := range data.Legendaries {
		count := plan.LegendaryCounts[leg.ID]
		if count > 0 {
			bonusCount := count
			if leg.MaxInstances > 0 && bonusCount > leg.MaxInstances {
				bonusCount = leg.MaxInstances
			}
			indBonus := leg.FirstBonus
			if bonusCount > 1 {
				indBonus += float64(bonusCount-1) * leg.Subsequent
			}
			legBonuses[leg.ID] = indBonus
			totalBonus += indBonus
		}
		if count < groupMinCounts[leg.Group] {
			groupMinCounts[leg.Group] = count
		}
	}

	groupBonusRates := map[models.LegendaryGroup]float64{
		models.GroupLessers: 0.20, models.GroupGreaters: 0.40, models.GroupMutants: 0.80, models.GroupAliens: 0.60, models.GroupMothers: 1.00,
	}

	for _, group := range []models.LegendaryGroup{models.GroupLessers, models.GroupGreaters, models.GroupMutants, models.GroupAliens, models.GroupMothers} {
		minCount := groupMinCounts[group]
		if minCount == math.MaxInt32 || minCount == 0 {
			continue
		}
		allowedClaims := plan.GroupBonusCount
		var claims int
		if group == models.GroupMutants || group == models.GroupMothers {
			// Unique legendaries: claimed once, regardless of the group hack
			claims = 1
		} else {
			claims = int(math.Min(float64(minCount), float64(allowedClaims)))
		}
		gb := float64(claims) * groupBonusRates[group]
		groupBonuses[group] = gb
		totalBonus += gb
	}

	totalBonus += allLegendariesBonus(plan)

	multiplier = 1.0 + totalBonus
	return
}

// allLegendariesBonus is the one-time boost for owning at least one of each
// Legendary in Groups 1-4.
func allLegendariesBonus(plan models.Plan) float64 {
	for _, leg := range data.Legendaries {
		if leg.Group != models.GroupMothers && plan.LegendaryCounts[leg.ID] < 1 {
			return 0
		}
	}
	return 1.0
}
