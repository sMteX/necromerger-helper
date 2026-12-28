package data

import (
	"fmt"

	"github.com/sMteX/necromerger-helper/internal/models"
)

// ItemCrate is the Crate's own cell on the board.
const ItemCrate models.ItemID = "crate"

// Items is everything that can be placed in a cell, in picker order.
var Items = buildItems()

var ItemsByID = func() map[models.ItemID]models.Item {
	byID := make(map[models.ItemID]models.Item, len(Items))
	for _, item := range Items {
		byID[item.ID] = item
	}
	return byID
}()

// LeveledID is the ID of an item with levels, like "grave_5".
func LeveledID(id string, level int) models.ItemID {
	return models.ItemID(fmt.Sprintf("%s_%d", id, level))
}

// leveled returns one item per level.
func leveled(id, name, label string, maxLevel int, kind models.ItemKind) []models.Item {
	items := make([]models.Item, 0, maxLevel)
	for level := 1; level <= maxLevel; level++ {
		items = append(items, models.Item{
			ID:    LeveledID(id, level),
			Name:  fmt.Sprintf("%s %d", name, level),
			Label: fmt.Sprintf("%s%d", label, level),
			Kind:  kind,
			Level: level,
		})
	}
	return items
}

func buildItems() []models.Item {
	var items []models.Item

	stations := []struct {
		id          models.StationID
		name, label string
		maxLevel    int
	}{
		{models.StationGrave, "Grave", "GRV", 5},
		{models.StationSupplyCupboard, "Supply Cupboard", "CUP", 5},
		{models.StationFoulChicken, "Foul Chicken", "CHK", 5},
		{models.StationAltar, "Altar", "ALT", 5},
		{models.StationLectern, "Lectern", "LECT", 5},
		{models.StationFridge, "Fridge", "FRDG", 5},
		{models.StationPortal, "Portal", "PORT", 5},
		{models.StationCrashedSaucer, "Crashed Saucer", "SAU", 5},
		{models.StationSoulGrinder, "Soul Grinder", "GRND", 2},
		{models.StationMeteor, "Meteor", "MET", 2},
		{models.StationPrism, "Prism", "PRSM", 2},
	}
	for _, s := range stations {
		items = append(items, leveled(string(s.id), s.name, s.label, s.maxLevel, models.ItemStation)...)
	}

	legendaryLabels := map[models.LegendaryID]string{
		models.Lich: "LICH", models.Gorgon: "GORG", models.Harpy: "HARP",
		models.Reaper: "REAP", models.Cyclops: "CYCLO", models.Archdemon: "ARCH",
		models.TheCursed: "CURSD", models.TheColossus: "COLOS", models.TheInfernal: "INFE",
		models.RoboChicken: "ROBO", models.ShieldBot: "SHLD", models.SoulStalker: "STLKR",
		models.Singularity: "SING", models.Binary: "BINA", models.Tercet: "TERC",
	}
	for _, l := range Legendaries {
		items = append(items, models.Item{
			ID: models.ItemID(l.ID), Name: l.Name, Label: legendaryLabels[l.ID], Kind: models.ItemLegendary,
			Unique: l.MaxInstances == 1,
		})
	}

	// resource cap buildings
	items = append(items, leveled("mana_pool", "Mana Pool", "POOL", 6, models.ItemOther)...)
	items = append(items, leveled("slime_vat", "Slime Vat", "VAT", 6, models.ItemOther)...)
	items = append(items, leveled("dark_store", "Dark Store", "DARK", 6, models.ItemOther)...)

	items = append(items, leveled("mana_golem", "Mana Golem", "MGOL", 3, models.ItemCreature)...)
	items = append(items, leveled("slime_golem", "Slime Golem", "SGOL", 3, models.ItemCreature)...)
	items = append(items, leveled("darkness_golem", "Darkness Golem", "DGOL", 3, models.ItemCreature)...)

	unique := func(id models.ItemID, name, label string, kind models.ItemKind) models.Item {
		return models.Item{ID: id, Name: name, Label: label, Kind: kind, Unique: true}
	}
	return append(items,
		unique("necromerger", "NecroMerger", "NECRO", models.ItemFixture),
		unique("unstable_rift", "Unstable Rift", "RIFT", models.ItemFixture),
		unique("store_o", "Store-O", "STORE", models.ItemFixture),
		unique(ItemCrate, "Crate", "CRATE", models.ItemFixture),
		unique("stab_o", "Stab-O", "STABO", models.ItemOther),
		unique("serv_o", "Serv-O", "SERVO", models.ItemOther),
		unique("cage", "Cage", "CAGE", models.ItemOther),
		unique("mech", "The Mech", "MECH", models.ItemCreature),
		unique("protector", "Protector", "PROT", models.ItemCreature),
		models.Item{ID: "other", Name: "Other", Label: "OTHER", Kind: models.ItemOther},
	)
}
