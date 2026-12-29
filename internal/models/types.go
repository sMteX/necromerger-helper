package models

type StationID string

const (
	StationGrave          StationID = "grave"
	StationSupplyCupboard StationID = "supply_cupboard"
	StationFoulChicken    StationID = "foul_chicken"
	StationAltar          StationID = "altar"
	StationLectern        StationID = "lectern"
	StationFridge         StationID = "fridge"
	StationPortal         StationID = "portal"
	StationCrashedSaucer  StationID = "crashed_saucer"
	StationSoulGrinder    StationID = "soul_grinder"
	StationMeteor         StationID = "meteor"
	StationPrism          StationID = "prism"
)

type LegendaryGroup int

const (
	GroupLessers LegendaryGroup = iota + 1
	GroupGreaters
	GroupMutants
	GroupAliens
	GroupMothers
)

type LegendaryID string

const (
	Lich        LegendaryID = "lich"
	Gorgon      LegendaryID = "gorgon"
	Harpy       LegendaryID = "harpy"
	Reaper      LegendaryID = "reaper"
	Cyclops     LegendaryID = "cyclops"
	Archdemon   LegendaryID = "archdemon"
	TheCursed   LegendaryID = "the_cursed"
	TheColossus LegendaryID = "the_colossus"
	TheInfernal LegendaryID = "the_infernal"
	RoboChicken LegendaryID = "robo_chicken"
	ShieldBot   LegendaryID = "shield_bot"
	SoulStalker LegendaryID = "soul_stalker"
	Singularity LegendaryID = "singularity"
	Binary      LegendaryID = "binary"
	Tercet      LegendaryID = "tercet"
)

type Legendary struct {
	ID           LegendaryID
	Name         string
	Group        LegendaryGroup
	FirstBonus   float64 // e.g., 0.10 for 10%
	Subsequent   float64 // e.g., 0.05 for 5%
	MaxInstances int     // 0 for uncapped
}

type ExperimentID string

const (
	ExpSeasoning    ExperimentID = "seasoning"
	ExpStrength     ExperimentID = "strength"
	ExpTaste        ExperimentID = "taste"
	ExpCapacity     ExperimentID = "capacity"
	ExpBodySnatcher ExperimentID = "body_snatcher"
	ExpWeakening    ExperimentID = "weakening"
	ExpDamageCap    ExperimentID = "damage_cap"
	ExpIceChest     ExperimentID = "ice_chest"
	ExpPoisonChest  ExperimentID = "poison_chest"
	ExpBloodChest   ExperimentID = "blood_chest"
	ExpMoonChest    ExperimentID = "moon_chest"
	ExpDeathChest   ExperimentID = "death_chest"
	ExpCosmicChest  ExperimentID = "cosmic_chest"
	ExpSeasoning2   ExperimentID = "seasoning_2"
	ExpStrength2    ExperimentID = "strength_2"
	ExpTaste2       ExperimentID = "taste_2"
	ExpCapacity2    ExperimentID = "capacity_2"
)

type ExperimentTier int

const (
	TierPre100 ExperimentTier = iota + 1
	TierPost100
)

type ExperimentLevel struct {
	Level     int
	Cost      int
	Value     float64
	PrevValue float64
}

type Experiment struct {
	ID        ExperimentID
	Name      string
	Tier      ExperimentTier
	Levels    []ExperimentLevel
	IsSpecial bool // For things like Body Snatcher
}

type RuneType string

const (
	RuneIce    RuneType = "Ice"
	RunePoison RuneType = "Poison"
	RuneBlood  RuneType = "Blood"
	RuneMoon   RuneType = "Moon"
	RuneDeath  RuneType = "Death"
	RuneCosmic RuneType = "Cosmic"
)

// RuneTypes lists the runes in the order they are shown in.
var RuneTypes = []RuneType{RuneIce, RunePoison, RuneBlood, RuneMoon, RuneDeath, RuneCosmic}

type ResourceType string

const (
	ResourceMana     ResourceType = "mana"
	ResourceSlime    ResourceType = "slime"
	ResourceDarkness ResourceType = "darkness"
)

type Plan struct {
	ID                   int                  `json:"id"`
	Name                 string               `json:"name"`
	DevourerLevel        int                  `json:"devourerLevel"`
	FeatTiers            int                  `json:"featTiers"`
	OtherMultiplier      float64              `json:"otherMultiplier"`  // The "Other" category (skins, etc.) - will already include the base 100% => e.g. 1.72
	GroupBonusCount      int                  `json:"groupBonusCount"`  // Number of times group bonuses can be claimed (default 1)
	LeftoverShards       int                  `json:"leftoverShards"`   // Shards remaining from previous prestige
	LegendaryCounts      map[LegendaryID]int  `json:"legendaryCounts"`  // the planned amount of legendaries
	ExperimentLevels     map[ExperimentID]int `json:"experimentLevels"` // the planned setup of experiments
	PossessedRunes       map[RuneType]int     `json:"possessedRunes"`
	PossessedLegendaries map[LegendaryID]int  `json:"possessedLegendaries"`
	Notes                string               `json:"notes"`
	Board                BoardState           `json:"board"` // endgame board layout
	Route                *Route               `json:"route"` // steps for filling the board, nil until made
}

// Route is a generated list of steps for filling the board. It is stored with the
// plan, so that it does not change while it is being followed.
type Route struct {
	Start    BoardState          `json:"start"`   // the layout it was made from
	Targets  map[LegendaryID]int `json:"targets"` // the planned Legendaries it was made for
	Have     map[LegendaryID]int `json:"have"`    // Legendaries owned at the start
	Runes    map[RuneType]int    `json:"runes"`   // runes owned at the start
	Cost     map[RuneType]int    `json:"cost"`    // runes needed for all steps
	Warnings []string            `json:"warnings"`
	Extra    map[RuneType]int    `json:"extra"` // part of the cost spent only to save work
	Steps    []RouteStep         `json:"steps"`
}

// RouteStep is one thing to do, with the state after doing it.
type RouteStep struct {
	Title   string              `json:"title"`
	Actions []string            `json:"actions"`
	Board   BoardState          `json:"board"`
	Runes   map[RuneType]int    `json:"runes"` // left over, negative when short
	Owned   map[LegendaryID]int `json:"owned"`
	Done    bool                `json:"done"`
	// Rearranged marks a step that only moves things around.
	Rearranged bool `json:"rearranged"`
}

// ── Endgame board ─────────────────────────────────────────────────────────────

// Board size is the maximum at the current game version.
const (
	BoardRows = 8
	BoardCols = 7
	CrateSize = 5
	// SkullyLimit is how many items Skully holds.
	SkullyLimit = 10
)

// ItemID identifies something occupying a cell; empty means a free cell.
type ItemID string

// BoardState is what is on the board and in its containers.
type BoardState struct {
	Cells  [BoardRows][BoardCols]ItemID `json:"cells"`
	Crate  [CrateSize][CrateSize]ItemID `json:"crate"`
	Skully []ItemID                     `json:"skully"` // stack, the last element is on top
}

type ItemKind int

const (
	ItemStation ItemKind = iota + 1
	ItemLegendary
	ItemCreature // golems and enemies
	ItemFixture  // cannot be put into the Crate
	ItemOther
)

type Item struct {
	ID     ItemID
	Name   string
	Label  string // short name shown in a cell, at most 5 characters
	Kind   ItemKind
	Level  int  // 0 for items without levels
	Unique bool // there can only be one, so placing it again moves it
}

type LegendaryRecipe struct {
	StationID StationID
	Levels    int
	ReturnsL1 bool
	Requires  []LegendaryID // For Mutants
}

type RuneCosts map[RuneType]int

// ── Champion summoning ────────────────────────────────────────────────────────

type ChampionID string

const (
	ChampionPeasant ChampionID = "Peasant"
	ChampionKnight  ChampionID = "Knight"
	ChampionCleric  ChampionID = "Cleric"
	ChampionPaladin ChampionID = "Paladin"
	ChampionRival   ChampionID = "Rival"
)

type CreatureID string

const (
	CreatureSkeleton    CreatureID = "skeleton"
	CreatureZombie      CreatureID = "zombie"
	CreatureMummy       CreatureID = "mummy"
	CreatureEyeMonster  CreatureID = "eye_monster"
	CreatureWerewolf    CreatureID = "werewolf"
	CreatureBat         CreatureID = "bat"
	CreatureShade       CreatureID = "shade"
	CreatureBanshee     CreatureID = "banshee"
	CreatureGhoul       CreatureID = "ghoul"
	CreatureImp         CreatureID = "imp"
	CreatureAbomination CreatureID = "abomination"
	CreatureDemon       CreatureID = "demon"
)

type ChampionType struct {
	ID        ChampionID
	Name      string
	Threshold int
	Creatures []CreatureID

	Rune             RuneType // main rune of the champion's chest
	RunesPerChestTap float64  // expected amount of the main rune per tap of a normal chest
}

// CreatureType describes a farmable creature and its summoning point values.
// MergePoints[k] = points awarded when merging 2x Lk into L(k+1),
// where L1 is created by merging 2x L2-parts (index 0).
type CreatureType struct {
	ID          CreatureID
	Name        string
	MergePoints []int
}

type PartLevel int

const (
	PartLevelOne PartLevel = 1
	PartLevelTwo PartLevel = 2
)

type StationDrop struct {
	CreatureID  CreatureID
	PartLevel   PartLevel
	Probability float64
}

type StationVariant struct {
	Level  int
	Hacked bool
	Cost   int
	Drops  []StationDrop
}

type SummoningStation struct {
	ID       StationID
	Name     string
	Resource ResourceType
	Variants []StationVariant
}
