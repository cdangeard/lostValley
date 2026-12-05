package world

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Content is the game's tunable data: crops, tools, the pace of time.
// It lives in assets/data/contenu.json so the game can be balanced without
// touching code, and the client reads the same file for names and labels.
type Content struct {
	Time struct {
		OnlineDaySeconds  float64  `json:"jourEnLigneSecondes"`   // real seconds per game day while someone plays
		OfflineDaySeconds float64  `json:"jourHorsLigneSecondes"` // real seconds per game day in an empty valley
		WakeHour          int      `json:"heureReveil"`           // morning starts here
		FaintHour         int      `json:"heureEvanouissement"`   // still awake at this hour: you faint
		DaysPerSeason     int      `json:"joursParSaison"`
		Seasons           []string `json:"saisons"`
		RainChance        float64  `json:"chancePluie"`
		MaxCatchUpDays    int      `json:"rattrapageMaxJours"` // longer absences are cut to this many simulated days
	} `json:"temps"`
	Energy struct {
		Max        int `json:"max"`
		AfterFaint int `json:"apresEvanouissement"`
	} `json:"energie"`
	Health struct {
		Max int `json:"max"`
	} `json:"vie"`
	WateringCanSize int                `json:"arrosoirCapacite"`
	Tools           map[string]ToolDef `json:"outils"`
	StarterTools    []string           `json:"outilsDeDepart"`
	StarterBag      map[string]int     `json:"sacDeDepart"`
	Plots           PlotRules          `json:"parcelles"`
	Mowing          struct {
		SeedChance   float64  `json:"chanceGraine"`
		Seeds        []string `json:"graines"`
		OblivionRate float64  `json:"chanceOubli"` // chance of a seed of oblivion, used to take back talent points
	} `json:"fauchage"`
	Crops     map[string]CropDef     `json:"cultures"`
	Food      map[string]int         `json:"nourriture"` // item → health restored when eaten
	Combat    CombatRules            `json:"combat"`
	Mist      MistRules              `json:"brume"`
	Creatures map[string]CreatureDef `json:"creatures"`
	Edge      struct {
		Population int      `json:"population"` // creatures kept at the forest edge
		Species    []string `json:"especes"`
	} `json:"lisiere"`
	Fauna     []FaunaSpawn           `json:"faune"` // wild creatures that can be tamed
	Taming    TamingRules            `json:"apprivoisement"`
	Progress  ProgressRules          `json:"progression"`
	Wave      WaveRules              `json:"vague"`
	Buildings map[string]BuildingDef `json:"batiments"`
	Domain    struct {
		UprootRadius int `json:"rayonDessouchage"` // uprooting a stump claims this many tiles around it
	} `json:"domaine"`
	Items map[string]string `json:"objets"`

	Villagers map[string]VillagerDef `json:"villageois"`
	Romance   RomanceRules           `json:"romance"`
	Cooking   map[string]DishDef     `json:"cuisine"` // dish → recipe and what eating it does
	Nature    map[string]*NatureDef  `json:"nature"`  // wild species: trees, rocks, plants

	// ConstellationFile names the talent graph, next to the content file.
	ConstellationFile string         `json:"constellation"`
	Constellation     *Constellation `json:"-"`

	seedToCrop  map[string]string
	natureOrder []string // Nature keys, sorted: the morning walks them in a fixed order
}

// FaunaSpawn keeps Count wild creatures of a species around the valley.
// Nocturnal species only come out at night.
type FaunaSpawn struct {
	Species string `json:"espece"`
	Count   int    `json:"nombre"`
}

// TamingRules tune taming and what captured creatures do.
type TamingRules struct {
	Cards          int `json:"cartes"`         // card slots each player has for captured creatures
	AppetiteMins   int `json:"appetitMinutes"` // game minutes before a creature eats again
	FollowerRadius int `json:"rayonCompagnon"` // a follower fights what comes this close to its player
	GuardRadius    int `json:"rayonGarde"`     // a guard fights what comes this close to its den
	NightHour      int `json:"heureNuit"`      // nocturnal creatures come out from this hour until morning
}

// TamingDef says how a species is tamed and what it does once tamed.
type TamingDef struct {
	Role       string         `json:"role"`              // production, garde or compagnon
	Habitat    string         `json:"habitat"`           // the building it needs in the domain
	Diet       map[string]int `json:"regime"`            // what it eats, the favourite first (higher)
	Steps      []TamingStep   `json:"etapes"`            // what to do with it, in order, before capturing it
	Mimic      []string       `json:"imite,omitempty"`   // the player's actions it copies once summoned
	Product    string         `json:"produit,omitempty"` // production: what it gives each morning it was fed
	StockMax   int            `json:"stockMax,omitempty"`
	Submission float64        `json:"soumission,omitempty"` // hostile species: gives in below this share of its health
}

// TamingStep is one thing to do with a wild creature to win it over.
type TamingStep struct {
	Kind  string   `json:"type"`               // StepSubdue, StepFeed, StepWalk or StepDrink
	Food  []string `json:"aliments,omitempty"` // StepFeed: what it accepts; empty = its whole regime
	Tiles int      `json:"cases,omitempty"`    // StepWalk: steps to take with it at your side
}

// Kinds of taming steps.
const (
	StepSubdue = "soumettre" // wear it down without killing it
	StepFeed   = "nourrir"
	StepWalk   = "marcher" // walk with it following
	StepDrink  = "boire"   // bring it next to water
)

// Actions a summoned creature can copy (TamingDef.Mimic).
const (
	MimicTill    = "labourer"
	MimicWater   = "arroser"
	MimicSow     = "semer"
	MimicHarvest = "recolter"
	MimicMow     = "faucher"
	MimicChop    = "couper"
	MimicMine    = "miner"
	MimicFight   = "combattre"
)

// Accepts reports whether item does for this feeding step.
func (s TamingStep) Accepts(item string, diet map[string]int) bool {
	if len(s.Food) == 0 {
		return diet[item] > 0
	}
	for _, f := range s.Food {
		if f == item {
			return true
		}
	}
	return false
}

// Roles of tamed creatures.
const (
	RoleProduction = "production"
	RoleGuard      = "garde"
	RoleCompanion  = "compagnon"
)

// Behaviours of wild creatures.
const (
	BehaviorHostile  = ""         // attacks players (the default)
	BehaviorPeaceful = "paisible" // never attacks; wanders and can be fed
)

// ProgressRules tune experience and levels.
type ProgressRules struct {
	FirstLevelXP int            `json:"xpPremierNiveau"` // experience from level 1 to 2
	LevelStepXP  int            `json:"xpParNiveau"`     // each next level needs this much more
	MaxLevel     int            `json:"niveauMax"`
	RefundCost   int            `json:"coutOubli"` // seeds of oblivion to take back one point
	XP           map[string]int `json:"xp"`        // activity → experience
}

// Activities that give experience (keys of ProgressRules.XP).
const (
	XPHarvest  = "recolte"
	XPTill     = "labour"
	XPSow      = "semis"
	XPWater    = "arrosage"
	XPResource = "ressource"
	XPUproot   = "dessouchage"
	XPBuild    = "construction"
	XPCreature = "creature"
	XPFeed     = "nourrir"
	XPTame     = "apprivoisement"
	XPProduce  = "production"
	XPCook     = "cuisine"
)

// OblivionSeed is the item spent to take back a talent point.
const OblivionSeed = "graine-oubli"

// ToolDef is one tool the player carries.
type ToolDef struct {
	Name   string      `json:"nom"`
	Energy int         `json:"energie"`          // energy spent per use
	Combat *ToolAttack `json:"combat,omitempty"` // nil: not a weapon
}

// Attack patterns, relative to the attacker's position and facing.
const (
	PatternFront = "devant" // the tile in front
	PatternArc   = "arc"    // the tile in front and its two neighbours across
	PatternCross = "croix"  // the four tiles around
	PatternLine2 = "ligne2" // two tiles straight ahead
)

// Tool effects in combat.
const (
	EffectUnearth = "deterre"  // hits burrowed creatures and brings them up
	EffectKnock   = "repousse" // pushes the creature back one tile
	EffectStun    = "etourdit" // the creature loses its next turn
)

// ToolAttack is what a tool does to a creature.
type ToolAttack struct {
	Pattern string `json:"motif"`
	Damage  int    `json:"degats"`
	Ticks   int    `json:"ticks"` // combat time the swing takes
	Effect  string `json:"effet,omitempty"`
}

// MistRules tune the Bois des Brumes: how far one sees in the mist.
type MistRules struct {
	Sight         int `json:"vue"`         // a player's sight in the mist, in tiles
	CreatureSight int `json:"vueMonstres"` // a creature's, when it or its prey is in the mist
}

// CombatRules tune the step-by-step combat.
type CombatRules struct {
	EngageRadius int     `json:"rayonEngagement"`  // a hostile creature this close puts a player "au pas"
	MoveTicks    int     `json:"ticksDeplacement"` // a player's step costs this many ticks
	RealTickMs   int     `json:"tickTempsReelMs"`  // with nobody au pas, creatures act at this real pace per tick
	TurnSeconds  float64 `json:"delaiTourSecondes"`
	FleeRadius   int     `json:"rayonFuite"` // leaving the game with a creature this close counts as falling

	// Aggro (see ai.go). Each species may override them.
	Sight    int `json:"vue"`          // a hostile creature spots a player this far, if nothing hides them
	Leash    int `json:"laisse"`       // it gives up a chase this far from its den
	Patience int `json:"patience"`     // ticks it searches where it last saw its prey
	Roam     int `json:"rayonErrance"` // it wanders this far from its den
}

// Creature traits: each one is undone by one tool.
const (
	TraitBurrow = "enfoui"   // hides underground between attacks; only the hoe reaches it there
	TraitFly    = "vol"      // flies over fences and obstacles; scarecrows keep it away
	TraitBark   = "ecorce"   // armour that the axe breaks for good
	TraitShell  = "carapace" // armour that the pickaxe goes through
)

// CreatureDef is one species.
type CreatureDef struct {
	Name      string `json:"nom"`
	HP        int    `json:"pv"`
	Armor     int    `json:"armure"`
	MoveTicks int    `json:"ticksDeplacement"`
	Attack    struct {
		Pattern string `json:"motif"`
		Damage  int    `json:"degats"`
		Windup  int    `json:"preparation"` // ticks between the warning and the blow
	} `json:"attaque"`
	Weakness  string             `json:"faiblesse"` // this tool deals double and ignores armour
	Trait     string             `json:"trait"`
	Loot      map[string]float64 `json:"butin"` // item → count; a fraction is a chance of one
	Behavior  string             `json:"comportement,omitempty"`
	Nocturnal bool               `json:"nocturne,omitempty"`
	Sight     int                `json:"vue,omitempty"`            // 0: combat.vue
	Leash     int                `json:"laisse,omitempty"`         // 0: combat.laisse
	Patience  int                `json:"patience,omitempty"`       // 0: combat.patience
	Taming    *TamingDef         `json:"apprivoisement,omitempty"` // nil: cannot be tamed
}

// WaveRules size the night attack on the fields.
type WaveRules struct {
	Hour         int      `json:"heure"`
	Base         int      `json:"base"`
	PerCrops     int      `json:"parCultures"` // one more creature per this many crops
	PerDays      int      `json:"parJours"`    // one more creature per this many days
	Max          int      `json:"max"`
	Radius       int      `json:"rayon,omitempty"` // pests come from the forest edge this close to the house (0: anywhere)
	EarlySpecies []string `json:"especesDebut"`
	Species      []string `json:"especes"`
	EarlyDays    int      `json:"joursAvantGrosses"` // before this day, only EarlySpecies come
}

// BuildingDef is something a player can build in the domain.
type BuildingDef struct {
	Name     string         `json:"nom"`
	W        int            `json:"largeur"`
	H        int            `json:"hauteur"`
	Cost     map[string]int `json:"cout"`
	Requires string         `json:"requiert,omitempty"` // another building that must stand in the domain
	HP       int            `json:"pv,omitempty"`       // > 0: creatures can break it
	Capacity int            `json:"capacite,omitempty"` // drying rack: crops per night
	Radius   int            `json:"rayon,omitempty"`    // scarecrow: how far crows keep away
}

// PlotRules says how fast untended plots decay. Counts are in game days.
type PlotRules struct {
	IdleDaysToWild     int `json:"joursSansSoinAvantFriche"` // tilled soil left empty and dry
	DryDaysToWither    int `json:"joursSecsAvantFane"`       // a growing crop left unwatered
	WitheredDaysToSeed int `json:"joursFaneAvantGraines"`    // a withered crop drops its seeds
	RipeDaysToSeed     int `json:"joursMurAvantGraines"`     // a ripe crop nobody harvests
}

// CropDef is one kind of crop.
type CropDef struct {
	Name           string  `json:"nom"`
	Seed           string  `json:"graine"`
	Days           int     `json:"jours"` // watered days to ripen
	Harvest        string  `json:"recolte"`
	Amount         int     `json:"quantite"`
	Mutation       string  `json:"mutation,omitempty"`       // wild variant its fallen seeds may turn into
	MutationChance float64 `json:"chanceMutation,omitempty"` // chance per fall of seeds
	Wild           bool    `json:"sauvage,omitempty"`        // grows without water and never withers
	SeedChance     float64 `json:"chanceGraine,omitempty"`   // chance a harvest also gives a seed back
	Regrow         int     `json:"repousse,omitempty"`       // > 0: picked, it bears again after this many watered days
}

// DishDef is a dish cooked at the pot. Eating it heals, gives energy back and
// grants Bonus (talent modifiers) until the next morning: one dish at a time.
type DishDef struct {
	Ingredients map[string]int `json:"ingredients"`
	HP          int            `json:"vie,omitempty"`
	Energy      int            `json:"energie,omitempty"`
	Bonus       map[string]int `json:"bonus,omitempty"`
	Description string         `json:"description,omitempty"`
}

// LoadContent reads and checks the content file, and the talent graph it
// names (a path relative to the content file).
func LoadContent(path string) (*Content, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c, err := ParseContent(raw)
	if err != nil {
		return nil, err
	}
	if c.ConstellationFile != "" {
		tree, err := LoadConstellation(filepath.Join(filepath.Dir(path), c.ConstellationFile))
		if err != nil {
			return nil, err
		}
		c.Constellation = tree
	}
	return c, nil
}

// ParseContent parses and checks content JSON.
func ParseContent(raw []byte) (*Content, error) {
	var c Content
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("parse content: %w", err)
	}
	if err := c.check(); err != nil {
		return nil, fmt.Errorf("parse content: %w", err)
	}
	return &c, nil
}

func (c *Content) check() error {
	if err := c.checkNature(); err != nil {
		return err
	}
	t := c.Time
	if t.OnlineDaySeconds <= 0 || t.OfflineDaySeconds <= 0 {
		return fmt.Errorf("day lengths must be positive")
	}
	if t.WakeHour < 0 || t.WakeHour > 23 || t.FaintHour < 0 || t.FaintHour >= t.WakeHour {
		return fmt.Errorf("need 0 <= faint hour < wake hour <= 23")
	}
	if t.DaysPerSeason <= 0 || len(t.Seasons) == 0 {
		return fmt.Errorf("need seasons")
	}
	if t.MaxCatchUpDays <= 0 {
		c.Time.MaxCatchUpDays = 120
	}
	if c.Energy.Max <= 0 || c.WateringCanSize <= 0 {
		return fmt.Errorf("energy max and watering can size must be positive")
	}
	for _, name := range c.StarterTools {
		if _, ok := c.Tools[name]; !ok {
			return fmt.Errorf("starter tool %q is not in outils", name)
		}
	}
	c.seedToCrop = map[string]string{}
	for id, crop := range c.Crops {
		if crop.Days <= 0 || crop.Harvest == "" || crop.Amount <= 0 || crop.Seed == "" {
			return fmt.Errorf("crop %q: needs graine, jours, recolte and quantite", id)
		}
		if crop.Mutation != "" {
			if _, ok := c.Crops[crop.Mutation]; !ok {
				return fmt.Errorf("crop %q mutates into unknown crop %q", id, crop.Mutation)
			}
		}
		if crop.Regrow < 0 || crop.Regrow > crop.Days {
			return fmt.Errorf("crop %q: repousse must be between 0 and jours", id)
		}
		if other, dup := c.seedToCrop[crop.Seed]; dup {
			return fmt.Errorf("crops %q and %q share seed %q", id, other, crop.Seed)
		}
		c.seedToCrop[crop.Seed] = id
	}
	if c.Health.Max <= 0 {
		return fmt.Errorf("vie.max must be positive")
	}
	for name, t := range c.Tools {
		if a := t.Combat; a != nil && (!validPattern(a.Pattern) || a.Ticks <= 0) {
			return fmt.Errorf("tool %q: bad combat pattern or ticks", name)
		}
	}
	if c.Combat.EngageRadius <= 0 || c.Combat.MoveTicks <= 0 || c.Combat.RealTickMs <= 0 || c.Combat.TurnSeconds <= 0 {
		return fmt.Errorf("combat: radius, ticks and delays must be positive")
	}
	if c.Combat.Sight <= 0 || c.Combat.Leash <= 0 || c.Combat.Patience <= 0 || c.Combat.Roam <= 0 {
		return fmt.Errorf("combat: vue, laisse, patience and rayonErrance must be positive")
	}
	for id, cr := range c.Creatures {
		if cr.HP <= 0 || cr.MoveTicks <= 0 || cr.Attack.Windup <= 0 || !validPattern(cr.Attack.Pattern) {
			return fmt.Errorf("creature %q: needs pv, ticksDeplacement, attaque.preparation and a known motif", id)
		}
		if cr.Weakness != "" {
			if _, ok := c.Tools[cr.Weakness]; !ok {
				return fmt.Errorf("creature %q is weak to unknown tool %q", id, cr.Weakness)
			}
		}
	}
	for _, list := range [][]string{c.Edge.Species, c.Wave.Species, c.Wave.EarlySpecies} {
		for _, sp := range list {
			if _, ok := c.Creatures[sp]; !ok {
				return fmt.Errorf("unknown creature %q in lisiere or vague", sp)
			}
		}
	}
	for id, cr := range c.Creatures {
		tm := cr.Taming
		if tm == nil {
			continue
		}
		if tm.Role != RoleProduction && tm.Role != RoleGuard && tm.Role != RoleCompanion {
			return fmt.Errorf("creature %q: unknown taming role %q", id, tm.Role)
		}
		if _, ok := c.Buildings[tm.Habitat]; !ok {
			return fmt.Errorf("creature %q lives in unknown building %q", id, tm.Habitat)
		}
		if len(tm.Diet) == 0 {
			return fmt.Errorf("creature %q: needs a regime to be tamed", id)
		}
		if len(tm.Steps) == 0 {
			if tm.Submission > 0 {
				tm.Steps = append(tm.Steps, TamingStep{Kind: StepSubdue})
			}
			tm.Steps = append(tm.Steps, TamingStep{Kind: StepFeed})
		}
		for i, st := range tm.Steps {
			switch st.Kind {
			case StepSubdue:
				if i != 0 || tm.Submission <= 0 {
					return fmt.Errorf("creature %q: soumettre must come first and needs soumission", id)
				}
			case StepFeed, StepDrink:
			case StepWalk:
				if st.Tiles <= 0 {
					return fmt.Errorf("creature %q: marcher needs cases", id)
				}
			default:
				return fmt.Errorf("creature %q: unknown taming step %q", id, st.Kind)
			}
		}
		for _, m := range tm.Mimic {
			switch m {
			case MimicTill, MimicWater, MimicSow, MimicHarvest, MimicMow, MimicChop, MimicMine, MimicFight:
			default:
				return fmt.Errorf("creature %q: cannot imitate %q", id, m)
			}
		}
		if tm.Role == RoleProduction && (tm.Product == "" || tm.StockMax <= 0) {
			return fmt.Errorf("creature %q: production needs produit and stockMax", id)
		}
	}
	for _, f := range c.Fauna {
		if _, ok := c.Creatures[f.Species]; !ok {
			return fmt.Errorf("unknown creature %q in faune", f.Species)
		}
	}
	if c.Taming.Cards <= 0 {
		c.Taming.Cards = 5
	}
	if c.Progress.FirstLevelXP <= 0 || c.Progress.MaxLevel <= 1 {
		return fmt.Errorf("progression: needs xpPremierNiveau and niveauMax")
	}
	if len(c.Wave.Species) == 0 || c.Wave.Hour < 0 || c.Wave.Hour > 23 {
		return fmt.Errorf("vague: needs especes and an hour")
	}
	for id, b := range c.Buildings {
		if b.W <= 0 || b.H <= 0 || len(b.Cost) == 0 {
			return fmt.Errorf("building %q: needs largeur, hauteur and cout", id)
		}
		if b.Requires != "" {
			if _, ok := c.Buildings[b.Requires]; !ok {
				return fmt.Errorf("building %q requires unknown building %q", id, b.Requires)
			}
		}
	}
	for _, s := range c.Mowing.Seeds {
		if _, ok := c.seedToCrop[s]; !ok {
			return fmt.Errorf("fauchage gives unknown seed %q", s)
		}
	}
	if err := c.checkVillagers(); err != nil {
		return err
	}
	return c.checkCooking()
}

func (c *Content) checkCooking() error {
	for id, dish := range c.Cooking {
		if c.Items[id] == "" {
			return fmt.Errorf("cuisine: dish %q needs a name in objets", id)
		}
		if len(dish.Ingredients) == 0 {
			return fmt.Errorf("cuisine: dish %q has no ingredients", id)
		}
		for in, n := range dish.Ingredients {
			if c.Items[in] == "" || n <= 0 {
				return fmt.Errorf("cuisine: dish %q uses unknown %q", id, in)
			}
		}
		for k := range dish.Bonus {
			if !knownMods[k] || k == ModGreenThumb || k == ModPackLeader {
				return fmt.Errorf("cuisine: dish %q has unknown bonus %q", id, k)
			}
		}
		if dish.HP <= 0 && dish.Energy <= 0 && len(dish.Bonus) == 0 {
			return fmt.Errorf("cuisine: dish %q does nothing", id)
		}
	}
	return nil
}

func validPattern(p string) bool {
	return p == PatternFront || p == PatternArc || p == PatternCross || p == PatternLine2
}

// CropForSeed returns the crop a seed item grows, or "".
func (c *Content) CropForSeed(item string) string { return c.seedToCrop[item] }

// onlineMinute is how much real time one game minute takes while someone plays.
func (c *Content) onlineMinute() time.Duration {
	return time.Duration(c.Time.OnlineDaySeconds / minutesPerDay * float64(time.Second))
}

func (c *Content) checkNature() error {
	c.natureOrder = c.natureOrder[:0]
	for id, n := range c.Nature {
		if n == nil {
			return fmt.Errorf("nature %q: empty", id)
		}
		if err := n.check(id, c); err != nil {
			return err
		}
		c.natureOrder = append(c.natureOrder, id)
	}
	sort.Strings(c.natureOrder)
	return nil
}
