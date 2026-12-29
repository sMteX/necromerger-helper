package calculator

import (
	"math"
	"slices"
	"sort"

	"github.com/sMteX/necromerger-helper/internal/data"
	"github.com/sMteX/necromerger-helper/internal/models"
)

type ChampionEfficiencyInput struct {
	ChampionID   models.ChampionID
	ManaCap      int
	SlimeCap     int
	DarknessCap  int
	SpeedPercent int // e.g. 185 means 1.85× multiplier

	// Production per hour, as shown in game. Optional; 0 means unknown.
	ManaPerHour     int
	SlimePerHour    int
	DarknessPerHour int

	ExtraChestTaps int // from experiments, for the selected champion's chest
}

type StationEfficiencyResult struct {
	StationName     string
	Level           int
	Hacked          bool
	Resource        models.ResourceType
	ExpectedSummons float64 // per full resource cap, 0 if the cap is unknown
	SummonsPerHour  float64 // 0 if the production rate is unknown
	RefillHours     float64 // 0 if the cap or the production rate is unknown

	// runes of the champion's type from its chests
	ExpectedRunes float64 // per full resource cap
	RunesPerHour  float64
}

type ChampionEfficiencyResult struct {
	Stations []StationEfficiencyResult // sorted by RunesPerHour, then ExpectedRunes, descending
}

// pointsPerL2Equiv returns the expected summoning points per L2-part-equivalent
// when merging all the way to maximum level.
// Formula: Σ_k MergePoints[k] / 2^(k+1)
func pointsPerL2Equiv(creature models.CreatureType) float64 {
	total := 0.0
	for k, pts := range creature.MergePoints {
		total += float64(pts) / math.Pow(2, float64(k+1))
	}
	return total
}

// expectedL2EquivPerTap returns the expected L2-part-equivalents contributed
// toward the given champion per tap of a station variant.
// L1 parts count as 0.5 (two needed to make one L2), L2 parts count as 1.0.
func expectedL2EquivPerTap(variant models.StationVariant, relevantCreatures map[models.CreatureID]struct{}) map[models.CreatureID]float64 {
	result := make(map[models.CreatureID]float64)
	for _, drop := range variant.Drops {
		if _, ok := relevantCreatures[drop.CreatureID]; !ok {
			continue
		}
		weight := 1.0
		if drop.PartLevel == models.PartLevelOne {
			weight = 0.5
		}
		result[drop.CreatureID] += drop.Probability * weight
	}
	return result
}

// RelevantResources lists the resources whose stations drop parts for the champion.
func RelevantResources(id models.ChampionID) []models.ResourceType {
	used := make(map[models.ResourceType]bool)
	for _, station := range data.SummoningStations {
		for _, variant := range station.Variants {
			for _, drop := range variant.Drops {
				if slices.Contains(data.ChampionsById[id].Creatures, drop.CreatureID) {
					used[station.Resource] = true
				}
			}
		}
	}

	var resources []models.ResourceType
	for _, r := range []models.ResourceType{models.ResourceMana, models.ResourceSlime, models.ResourceDarkness} {
		if used[r] {
			resources = append(resources, r)
		}
	}
	return resources
}

func CalculateChampionEfficiency(input ChampionEfficiencyInput) ChampionEfficiencyResult {
	champion, ok := data.ChampionsById[input.ChampionID]
	if !ok {
		return ChampionEfficiencyResult{}
	}

	speedMultiplier := float64(input.SpeedPercent) / 100.0

	relevantCreatures := make(map[models.CreatureID]struct{}, len(champion.Creatures))
	for _, cid := range champion.Creatures {
		relevantCreatures[cid] = struct{}{}
	}

	capFor := map[models.ResourceType]int{
		models.ResourceMana:     input.ManaCap,
		models.ResourceSlime:    input.SlimeCap,
		models.ResourceDarkness: input.DarknessCap,
	}
	rateFor := map[models.ResourceType]int{
		models.ResourceMana:     input.ManaPerHour,
		models.ResourceSlime:    input.SlimePerHour,
		models.ResourceDarkness: input.DarknessPerHour,
	}

	var results []StationEfficiencyResult

	runesPerSummon := float64(data.ChestBaseTaps+input.ExtraChestTaps) * champion.RunesPerChestTap

	for _, station := range data.SummoningStations {
		cap, rate := capFor[station.Resource], rateFor[station.Resource]

		for _, variant := range station.Variants {
			l2EquivPerTap := expectedL2EquivPerTap(variant, relevantCreatures)

			expectedPointsPerTap := 0.0
			for cid, l2Equiv := range l2EquivPerTap {
				creature := data.Creatures[cid]
				expectedPointsPerTap += l2Equiv * pointsPerL2Equiv(creature)
			}

			summonsPerTap := expectedPointsPerTap * speedMultiplier / float64(champion.Threshold)
			result := StationEfficiencyResult{
				StationName:     station.Name,
				Level:           variant.Level,
				Hacked:          variant.Hacked,
				Resource:        station.Resource,
				ExpectedSummons: float64(cap/variant.Cost) * summonsPerTap,
				// not rounded to whole taps: leftovers carry over between refills
				SummonsPerHour: float64(rate) / float64(variant.Cost) * summonsPerTap,
			}
			if cap > 0 && rate > 0 {
				result.RefillHours = float64(cap) / float64(rate)
			}
			result.ExpectedRunes = result.ExpectedSummons * runesPerSummon
			result.RunesPerHour = result.SummonsPerHour * runesPerSummon
			if result.ExpectedSummons > 0 || result.SummonsPerHour > 0 {
				results = append(results, result)
			}
		}
	}

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].RunesPerHour != results[j].RunesPerHour {
			return results[i].RunesPerHour > results[j].RunesPerHour
		}
		return results[i].ExpectedRunes > results[j].ExpectedRunes
	})

	return ChampionEfficiencyResult{Stations: results}
}
