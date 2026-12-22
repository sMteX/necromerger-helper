package data

import "github.com/sMteX/necromerger-helper/internal/models"

var LegendaryRecipes = map[models.LegendaryID]models.LegendaryRecipe{
	models.Lich:        {StationID: models.StationGrave, Levels: 5, ReturnsL1: true},
	models.Gorgon:      {StationID: models.StationSupplyCupboard, Levels: 5, ReturnsL1: true},
	models.Harpy:       {StationID: models.StationAltar, Levels: 5, ReturnsL1: true},
	models.Reaper:      {StationID: models.StationLectern, Levels: 5, ReturnsL1: true},
	models.Cyclops:     {StationID: models.StationFridge, Levels: 5, ReturnsL1: true},
	models.Archdemon:   {StationID: models.StationPortal, Levels: 5, ReturnsL1: true},
	models.RoboChicken: {StationID: models.StationFoulChicken, Levels: 5, ReturnsL1: false},
	models.ShieldBot:   {StationID: models.StationCrashedSaucer, Levels: 5, ReturnsL1: true},
	models.SoulStalker: {StationID: models.StationSoulGrinder, Levels: 2, ReturnsL1: true},

	models.TheCursed:   {Requires: []models.LegendaryID{models.Lich, models.Reaper}},
	models.TheColossus: {Requires: []models.LegendaryID{models.Gorgon, models.Cyclops}},
	models.TheInfernal: {Requires: []models.LegendaryID{models.Harpy, models.Archdemon}},
}

var LegendaryGroupNames = map[models.LegendaryGroup]string{
	models.GroupLessers:  "Lessers",
	models.GroupGreaters: "Greaters",
	models.GroupMutants:  "Mutants",
	models.GroupAliens:   "Aliens",
	models.GroupMothers:  "Mother's",
}

var (
	LegendaryLich        = models.Legendary{ID: models.Lich, Name: "Lich", Group: models.GroupLessers, FirstBonus: 0.10, Subsequent: 0.05}
	LegendaryGorgon      = models.Legendary{ID: models.Gorgon, Name: "Gorgon", Group: models.GroupLessers, FirstBonus: 0.10, Subsequent: 0.05}
	LegendaryHarpy       = models.Legendary{ID: models.Harpy, Name: "Harpy", Group: models.GroupLessers, FirstBonus: 0.10, Subsequent: 0.05}
	LegendaryReaper      = models.Legendary{ID: models.Reaper, Name: "Reaper", Group: models.GroupGreaters, FirstBonus: 0.20, Subsequent: 0.10}
	LegendaryCyclops     = models.Legendary{ID: models.Cyclops, Name: "Cyclops", Group: models.GroupGreaters, FirstBonus: 0.20, Subsequent: 0.10}
	LegendaryArchdemon   = models.Legendary{ID: models.Archdemon, Name: "Archdemon", Group: models.GroupGreaters, FirstBonus: 0.20, Subsequent: 0.10, MaxInstances: 4}
	LegendaryTheCursed   = models.Legendary{ID: models.TheCursed, Name: "The Cursed", Group: models.GroupMutants, FirstBonus: 0.40, MaxInstances: 1}
	LegendaryTheColossus = models.Legendary{ID: models.TheColossus, Name: "The Colossus", Group: models.GroupMutants, FirstBonus: 0.40, MaxInstances: 1}
	LegendaryTheInfernal = models.Legendary{ID: models.TheInfernal, Name: "The Infernal", Group: models.GroupMutants, FirstBonus: 0.40, MaxInstances: 1}
	LegendaryRoboChicken = models.Legendary{ID: models.RoboChicken, Name: "Robo Chicken", Group: models.GroupAliens, FirstBonus: 0.20, Subsequent: 0.10, MaxInstances: 4}
	LegendaryShieldBot   = models.Legendary{ID: models.ShieldBot, Name: "Shield Bot", Group: models.GroupAliens, FirstBonus: 0.30, Subsequent: 0.15, MaxInstances: 4}
	LegendarySoulStalker = models.Legendary{ID: models.SoulStalker, Name: "Soul Stalker", Group: models.GroupAliens, FirstBonus: 0.40, Subsequent: 0.20}
	LegendarySingularity = models.Legendary{ID: models.Singularity, Name: "Singularity", Group: models.GroupMothers, FirstBonus: 0.50, MaxInstances: 1}
	LegendaryBinary      = models.Legendary{ID: models.Binary, Name: "Binary", Group: models.GroupMothers, FirstBonus: 0.50, MaxInstances: 1}
	LegendaryTercet      = models.Legendary{ID: models.Tercet, Name: "Tercet", Group: models.GroupMothers, FirstBonus: 0.50, MaxInstances: 1}
)
var Legendaries = []models.Legendary{
	LegendaryLich,
	LegendaryGorgon,
	LegendaryHarpy,
	LegendaryReaper,
	LegendaryCyclops,
	LegendaryArchdemon,
	LegendaryTheCursed,
	LegendaryTheColossus,
	LegendaryTheInfernal,
	LegendaryRoboChicken,
	LegendaryShieldBot,
	LegendarySoulStalker,
	LegendarySingularity,
	LegendaryBinary,
	LegendaryTercet,
}
var LegendariesById = map[models.LegendaryID]models.Legendary{
	models.Lich:        LegendaryLich,
	models.Gorgon:      LegendaryGorgon,
	models.Harpy:       LegendaryHarpy,
	models.Reaper:      LegendaryReaper,
	models.Cyclops:     LegendaryCyclops,
	models.Archdemon:   LegendaryArchdemon,
	models.TheCursed:   LegendaryTheCursed,
	models.TheColossus: LegendaryTheColossus,
	models.TheInfernal: LegendaryTheInfernal,
	models.RoboChicken: LegendaryRoboChicken,
	models.ShieldBot:   LegendaryShieldBot,
	models.SoulStalker: LegendarySoulStalker,
	models.Singularity: LegendarySingularity,
	models.Binary:      LegendaryBinary,
	models.Tercet:      LegendaryTercet,
}
