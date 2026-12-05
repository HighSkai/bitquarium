package art

import (
	"math"
	"math/rand/v2"

	"github.com/HighSkai/bitquarium/internal/canvas"
	"github.com/HighSkai/bitquarium/internal/palette"
)

// Species is what every fish of a kind shares: its body plan, colors to pick
// from, and how it behaves.
type Species struct {
	Name string

	Len      [2]float64 // body length range, px (tail not included)
	Height   float64    // body depth as a share of length
	Top      float64    // share of the depth above the midline (a flat back is low)
	Peak     float64    // where the body is deepest: 0 nose … 1 tail
	Ped      float64    // tail-stalk thickness as a share of the deepest point
	Body     []string
	Accent   []string
	Accent2  []string
	Fins     []string // nil: fins match the body
	TailFins []string // nil: the tail matches the fins
	Pattern  string   // neon, cardinal, bars, spots, wedge, twotone, stripe, diagonal
	Tail     string   // fork, fan, lyre, veil
	TailLen  float64  // as a share of body length
	Dorsal   string   // small, tall, sail, long, low
	Anal     string   // small, sail, long
	Pelvic   string   // threads, feelers

	Zone   [2]float64 // depth band it swims in: 0 surface … 1 sand
	Speed  float64    // cruising speed, px/s
	Group  [2]int     // how many swim together
	Bottom bool       // forages on the sand
	Glass  bool       // grazes the front glass
	Home   float64    // stays within this many pixels of home (0: roams)
	School bool       // swims in a school; other species keep to themselves
	Rare   bool       // turns up in only some tanks
	Star   bool       // can be the tank's centerpiece
	Lure   string     // a glowing lure on a stalk: head or chin
	Teeth  bool       // fangs show at the mouth
	Face   string     // blob: a soft nose sagging over a glum frown
}

// Freshwater is the freshwater cast, from the fish table in PLAN.md.
var Freshwater = []*Species{
	{Name: "neon tetra", Len: [2]float64{10, 12}, Height: 0.3, Top: 0.5, Peak: 0.35, Ped: 0.3,
		Body: []string{"silver"}, Accent: []string{"neon blue"}, Accent2: []string{"red"}, Pattern: "neon",
		Tail: "fork", TailLen: 0.35, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.25, 0.7}, Speed: 16, Group: [2]int{5, 8}, School: true},
	{Name: "cardinal tetra", Len: [2]float64{10, 12}, Height: 0.3, Top: 0.5, Peak: 0.35, Ped: 0.3,
		Body: []string{"silver"}, Accent: []string{"neon blue"}, Accent2: []string{"red"}, Pattern: "cardinal",
		Tail: "fork", TailLen: 0.35, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.25, 0.7}, Speed: 16, Group: [2]int{5, 8}, School: true},
	{Name: "harlequin rasbora", Len: [2]float64{11, 13}, Height: 0.36, Top: 0.5, Peak: 0.35, Ped: 0.3,
		Body: []string{"copper", "coral"}, Accent: []string{"matte black"}, Pattern: "wedge",
		Tail: "fork", TailLen: 0.38, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.2, 0.65}, Speed: 15, Group: [2]int{4, 7}, School: true},
	{Name: "guppy", Len: [2]float64{8, 10}, Height: 0.3, Top: 0.5, Peak: 0.3, Ped: 0.4,
		Body: []string{"silver", "sage"}, Fins: []string{"orange", "yellow", "cobalt", "hot pink", "red", "violet-blue"}, Pattern: "spots",
		Tail: "fan", TailLen: 0.85, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.1, 0.55}, Speed: 12, Group: [2]int{3, 6}},
	{Name: "betta", Len: [2]float64{13, 15}, Height: 0.34, Top: 0.5, Peak: 0.35, Ped: 0.45,
		Body: []string{"red", "crimson", "cobalt", "violet", "magenta"}, Pattern: "",
		Tail: "veil", TailLen: 1.1, Dorsal: "long", Anal: "long",
		Zone: [2]float64{0.08, 0.45}, Speed: 6, Group: [2]int{1, 1}, Star: true},
	{Name: "angelfish", Len: [2]float64{14, 17}, Height: 0.95, Top: 0.5, Peak: 0.3, Ped: 0.12,
		Body: []string{"silver"}, Accent: []string{"matte black"}, Pattern: "bars",
		Tail: "lyre", TailLen: 0.55, Dorsal: "sail", Anal: "sail", Pelvic: "threads",
		Zone: [2]float64{0.25, 0.6}, Speed: 8, Group: [2]int{2, 2}, Star: true},
	{Name: "dwarf gourami", Len: [2]float64{15, 18}, Height: 0.5, Top: 0.5, Peak: 0.4, Ped: 0.3,
		Body: []string{"coral", "orange"}, Accent: []string{"cobalt"}, Pattern: "diagonal",
		Tail: "fan", TailLen: 0.35, Dorsal: "low", Anal: "long", Pelvic: "feelers",
		Zone: [2]float64{0.1, 0.5}, Speed: 7, Group: [2]int{1, 2}, Star: true},
	{Name: "hatchetfish", Len: [2]float64{10, 12}, Height: 0.55, Top: 0.15, Peak: 0.45, Ped: 0.2,
		Body: []string{"silver"}, Pattern: "",
		Tail: "fork", TailLen: 0.35, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.02, 0.1}, Speed: 13, Group: [2]int{3, 5}, School: true},
	{Name: "corydoras", Len: [2]float64{11, 13}, Height: 0.42, Top: 0.65, Peak: 0.35, Ped: 0.3,
		Body: []string{"ochre", "pumice", "stone"}, Accent: []string{"matte black"}, Pattern: "spots",
		Tail: "fork", TailLen: 0.35, Dorsal: "tall", Anal: "small",
		Zone: [2]float64{0.95, 1}, Speed: 9, Group: [2]int{2, 4}, Bottom: true},
	{Name: "otocinclus", Len: [2]float64{8, 10}, Height: 0.25, Top: 0.5, Peak: 0.35, Ped: 0.35,
		Body: []string{"sage", "olive green"}, Accent: []string{"matte black"}, Pattern: "stripe",
		Tail: "fork", TailLen: 0.35, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.15, 0.9}, Speed: 3, Group: [2]int{1, 3}, Glass: true},
	{Name: "zebra danio", Len: [2]float64{9, 11}, Height: 0.25, Top: 0.5, Peak: 0.35, Ped: 0.35,
		Body: []string{"cream leaf"}, Accent: []string{"cobalt"}, Pattern: "stripes",
		Tail: "fork", TailLen: 0.4, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.05, 0.45}, Speed: 18, Group: [2]int{3, 6}, School: true},
	{Name: "cherry barb", Len: [2]float64{9, 11}, Height: 0.36, Top: 0.5, Peak: 0.38, Ped: 0.32,
		Body: []string{"red", "crimson"}, Accent: []string{"burgundy"}, Pattern: "stripe",
		Tail: "fork", TailLen: 0.38, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.3, 0.8}, Speed: 11, Group: [2]int{1, 3}},
	{Name: "platy", Len: [2]float64{10, 12}, Height: 0.45, Top: 0.5, Peak: 0.4, Ped: 0.35,
		Body: []string{"orange", "red", "yellow", "cobalt"}, Pattern: "",
		Tail: "fan", TailLen: 0.35, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.15, 0.7}, Speed: 9, Group: [2]int{1, 3}},
	{Name: "dalmatian molly", Len: [2]float64{12, 14}, Height: 0.42, Top: 0.5, Peak: 0.4, Ped: 0.35,
		Body: []string{"crackle white"}, Accent: []string{"matte black"}, Pattern: "spots",
		Tail: "fan", TailLen: 0.4, Dorsal: "long", Anal: "small",
		Zone: [2]float64{0.1, 0.6}, Speed: 9, Group: [2]int{1, 2}},
	{Name: "rummy-nose tetra", Len: [2]float64{10, 12}, Height: 0.28, Top: 0.5, Peak: 0.35, Ped: 0.3,
		Body: []string{"silver"}, Accent: []string{"red"}, Pattern: "head",
		Tail: "fork", TailLen: 0.38, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.3, 0.7}, Speed: 15, Group: [2]int{4, 7}, School: true},
	{Name: "kuhli loach", Len: [2]float64{16, 20}, Height: 0.14, Top: 0.5, Peak: 0.4, Ped: 0.6,
		Body: []string{"orange", "ochre"}, Accent: []string{"matte black"}, Pattern: "bands",
		Tail: "fan", TailLen: 0.15, Dorsal: "back", Anal: "back",
		Zone: [2]float64{0.95, 1}, Speed: 6, Group: [2]int{1, 3}, Bottom: true},
	{Name: "bristlenose pleco", Len: [2]float64{14, 16}, Height: 0.32, Top: 0.7, Peak: 0.3, Ped: 0.35,
		Body: []string{"elm bark", "olive green"}, Accent: []string{"pumice"}, Pattern: "spots",
		Tail: "fan", TailLen: 0.3, Dorsal: "tall", Anal: "small",
		Zone: [2]float64{0.95, 1}, Speed: 4, Group: [2]int{1, 1}, Bottom: true},
	{Name: "pearl gourami", Len: [2]float64{16, 18}, Height: 0.45, Top: 0.5, Peak: 0.4, Ped: 0.3,
		Body: []string{"pumice", "sage"}, Accent: []string{"porcelain"}, Pattern: "spots",
		Tail: "fan", TailLen: 0.35, Dorsal: "low", Anal: "long", Pelvic: "feelers",
		Zone: [2]float64{0.1, 0.5}, Speed: 7, Group: [2]int{1, 2}, Star: true},
	{Name: "german blue ram", Len: [2]float64{9, 11}, Height: 0.5, Top: 0.5, Peak: 0.38, Ped: 0.3,
		Body: []string{"yellow"}, Accent: []string{"cobalt"}, Pattern: "spots",
		Tail: "fan", TailLen: 0.35, Dorsal: "low", Anal: "small",
		Zone: [2]float64{0.7, 0.95}, Speed: 6, Group: [2]int{1, 2}, Home: 40, Star: true},

	// rare and big
	{Name: "discus", Len: [2]float64{24, 30}, Height: 0.95, Top: 0.5, Peak: 0.45, Ped: 0.12,
		Body: []string{"cobalt", "coral", "red", "yellow"}, Accent: []string{"orange", "neon blue"}, Pattern: "wavy",
		Tail: "fan", TailLen: 0.22, Dorsal: "long", Anal: "long",
		Zone: [2]float64{0.25, 0.65}, Speed: 6, Group: [2]int{1, 1}, Rare: true},
	{Name: "oscar", Len: [2]float64{28, 34}, Height: 0.5, Top: 0.5, Peak: 0.4, Ped: 0.3,
		Body: []string{"olive green", "dark leaf"}, Accent: []string{"orange"}, Pattern: "blotch",
		Tail: "fan", TailLen: 0.3, Dorsal: "low", Anal: "small",
		Zone: [2]float64{0.3, 0.8}, Speed: 8, Group: [2]int{1, 1}, Rare: true},
	{Name: "clown loach", Len: [2]float64{22, 26}, Height: 0.33, Top: 0.55, Peak: 0.35, Ped: 0.3,
		Body: []string{"orange"}, Accent: []string{"matte black"}, Pattern: "bars3",
		Tail: "fork", TailLen: 0.35, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.75, 1}, Speed: 9, Group: [2]int{1, 1}, Bottom: true, Rare: true},
	{Name: "silver arowana", Len: [2]float64{40, 46}, Height: 0.25, Top: 0.35, Peak: 0.5, Ped: 0.35,
		Body: []string{"silver"}, Pattern: "",
		Tail: "fan", TailLen: 0.2, Dorsal: "back", Anal: "back",
		Zone: [2]float64{0.02, 0.15}, Speed: 9, Group: [2]int{1, 1}, Rare: true},
	{Name: "common pleco", Len: [2]float64{30, 34}, Height: 0.3, Top: 0.7, Peak: 0.3, Ped: 0.35,
		Body: []string{"elm bark"}, Accent: []string{"ochre"}, Pattern: "spots",
		Tail: "fork", TailLen: 0.3, Dorsal: "tall", Anal: "small",
		Zone: [2]float64{0.95, 1}, Speed: 4, Group: [2]int{1, 1}, Bottom: true, Rare: true},
}

// Reef is the reef cast, from the fish table in PLAN.md.
var Reef = []*Species{
	{Name: "clownfish", Len: [2]float64{12, 14}, Height: 0.48, Top: 0.5, Peak: 0.38, Ped: 0.35,
		Body: []string{"orange"}, Accent: []string{"porcelain"}, Accent2: []string{"matte black"}, Pattern: "clown",
		Tail: "fan", TailLen: 0.35, Dorsal: "low", Anal: "small",
		Zone: [2]float64{0.6, 0.92}, Speed: 8, Group: [2]int{2, 2}, Home: 18},
	{Name: "blue tang", Len: [2]float64{18, 22}, Height: 0.6, Top: 0.5, Peak: 0.45, Ped: 0.2,
		Body: []string{"cobalt"}, Accent: []string{"matte black"}, TailFins: []string{"yellow"}, Pattern: "palette",
		Tail: "fork", TailLen: 0.35, Dorsal: "long", Anal: "long",
		Zone: [2]float64{0.15, 0.6}, Speed: 18, Group: [2]int{1, 1}, Star: true},
	{Name: "yellow tang", Len: [2]float64{15, 18}, Height: 0.85, Top: 0.5, Peak: 0.45, Ped: 0.18,
		Body: []string{"yellow"}, Pattern: "",
		Tail: "fan", TailLen: 0.3, Dorsal: "long", Anal: "long",
		Zone: [2]float64{0.3, 0.75}, Speed: 12, Group: [2]int{1, 1}, Star: true},
	{Name: "royal gramma", Len: [2]float64{9, 11}, Height: 0.33, Top: 0.5, Peak: 0.35, Ped: 0.35,
		Body: []string{"purple"}, Accent: []string{"yellow"}, Pattern: "twotone",
		Tail: "fork", TailLen: 0.35, Dorsal: "low", Anal: "small",
		Zone: [2]float64{0.5, 0.85}, Speed: 7, Group: [2]int{1, 2}, Home: 30},
	{Name: "green chromis", Len: [2]float64{8, 10}, Height: 0.4, Top: 0.5, Peak: 0.4, Ped: 0.3,
		Body: []string{"blue-green"}, Pattern: "",
		Tail: "fork", TailLen: 0.4, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.2, 0.6}, Speed: 15, Group: [2]int{4, 7}, School: true},
	{Name: "firefish", Len: [2]float64{11, 13}, Height: 0.22, Top: 0.5, Peak: 0.35, Ped: 0.4,
		Body: []string{"porcelain"}, Accent: []string{"persimmon", "red"}, Pattern: "twotone",
		Tail: "fan", TailLen: 0.4, Dorsal: "tall", Anal: "small",
		Zone: [2]float64{0.75, 0.92}, Speed: 6, Group: [2]int{1, 2}, Home: 14},
	{Name: "mandarin", Len: [2]float64{8, 10}, Height: 0.38, Top: 0.55, Peak: 0.35, Ped: 0.35,
		Body: []string{"cobalt"}, Accent: []string{"orange"}, Pattern: "diagonal",
		Tail: "fan", TailLen: 0.35, Dorsal: "tall", Anal: "small",
		Zone: [2]float64{0.95, 1}, Speed: 5, Group: [2]int{1, 1}, Bottom: true},
	{Name: "six-line wrasse", Len: [2]float64{9, 11}, Height: 0.3, Top: 0.5, Peak: 0.35, Ped: 0.35,
		Body: []string{"violet-blue"}, Accent: []string{"orange"}, Pattern: "stripes",
		Tail: "fan", TailLen: 0.3, Dorsal: "low", Anal: "small",
		Zone: [2]float64{0.4, 0.85}, Speed: 12, Group: [2]int{1, 1}, Home: 60},
	{Name: "flame angelfish", Len: [2]float64{11, 13}, Height: 0.6, Top: 0.5, Peak: 0.4, Ped: 0.25,
		Body: []string{"red", "persimmon"}, Accent: []string{"matte black"}, Pattern: "bands",
		Tail: "fan", TailLen: 0.3, Dorsal: "long", Anal: "long",
		Zone: [2]float64{0.4, 0.85}, Speed: 8, Group: [2]int{1, 1}, Home: 50},
	{Name: "banggai cardinal", Len: [2]float64{10, 12}, Height: 0.6, Top: 0.5, Peak: 0.4, Ped: 0.25,
		Body: []string{"silver"}, Accent: []string{"matte black"}, Pattern: "bars",
		Tail: "fork", TailLen: 0.4, Dorsal: "tall", Anal: "long",
		Zone: [2]float64{0.3, 0.7}, Speed: 4, Group: [2]int{1, 3}},
	{Name: "yellow watchman goby", Len: [2]float64{9, 11}, Height: 0.25, Top: 0.55, Peak: 0.3, Ped: 0.4,
		Body: []string{"yellow"}, Accent: []string{"cobalt"}, Pattern: "spots",
		Tail: "fan", TailLen: 0.3, Dorsal: "tall", Anal: "small",
		Zone: [2]float64{0.95, 1}, Speed: 5, Group: [2]int{1, 1}, Bottom: true, Home: 20},
	{Name: "bicolor blenny", Len: [2]float64{9, 11}, Height: 0.25, Top: 0.5, Peak: 0.3, Ped: 0.4,
		Body: []string{"purple", "cobalt"}, Accent: []string{"orange"}, Pattern: "twotone",
		Tail: "fan", TailLen: 0.3, Dorsal: "low", Anal: "small",
		Zone: [2]float64{0.6, 0.9}, Speed: 4, Group: [2]int{1, 1}, Home: 20},
	{Name: "powder blue tang", Len: [2]float64{16, 18}, Height: 0.6, Top: 0.5, Peak: 0.45, Ped: 0.2,
		Body: []string{"neon blue"}, Accent: []string{"matte black"}, TailFins: []string{"porcelain"}, Pattern: "head",
		Tail: "fork", TailLen: 0.35, Dorsal: "long", Anal: "long",
		Zone: [2]float64{0.2, 0.6}, Speed: 16, Group: [2]int{1, 1}, Star: true},

	// rare and big
	{Name: "emperor angelfish", Len: [2]float64{26, 32}, Height: 0.6, Top: 0.5, Peak: 0.42, Ped: 0.22,
		Body: []string{"cobalt"}, Accent: []string{"yellow"}, TailFins: []string{"yellow"}, Pattern: "stripes",
		Tail: "fan", TailLen: 0.25, Dorsal: "long", Anal: "long",
		Zone: [2]float64{0.3, 0.75}, Speed: 9, Group: [2]int{1, 1}, Rare: true},
	{Name: "moorish idol", Len: [2]float64{22, 26}, Height: 0.95, Top: 0.55, Peak: 0.4, Ped: 0.15,
		Body: []string{"crackle white"}, Accent: []string{"matte black"}, Accent2: []string{"yellow"}, Pattern: "idol",
		Tail: "fork", TailLen: 0.3, Dorsal: "sail", Anal: "small",
		Zone: [2]float64{0.2, 0.65}, Speed: 10, Group: [2]int{1, 1}, Rare: true},
	{Name: "lionfish", Len: [2]float64{24, 30}, Height: 0.45, Top: 0.5, Peak: 0.38, Ped: 0.3,
		Body: []string{"crackle white"}, Accent: []string{"burgundy", "red"}, Pattern: "bands",
		Tail: "fan", TailLen: 0.3, Dorsal: "tall", Anal: "small", Pelvic: "threads",
		Zone: [2]float64{0.4, 0.85}, Speed: 4, Group: [2]int{1, 1}, Rare: true},
	{Name: "porcupine puffer", Len: [2]float64{22, 26}, Height: 0.6, Top: 0.5, Peak: 0.45, Ped: 0.3,
		Body: []string{"ochre", "pumice"}, Accent: []string{"matte black"}, Pattern: "spots",
		Tail: "fan", TailLen: 0.22, Dorsal: "back", Anal: "back",
		Zone: [2]float64{0.3, 0.8}, Speed: 5, Group: [2]int{1, 1}, Rare: true},
}

// Twilight is the cast of the twilight zone, a few hundred meters down: small
// silver and dark fish dotted with glowing photophores.
var Twilight = []*Species{
	{Name: "lanternfish", Len: [2]float64{8, 10}, Height: 0.28, Top: 0.5, Peak: 0.35, Ped: 0.3,
		Body: []string{"slate"}, Accent: []string{"glow cyan"}, Pattern: "photophores",
		Tail: "fork", TailLen: 0.38, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.2, 0.8}, Speed: 12, Group: [2]int{3, 6}, School: true},
	{Name: "marine hatchetfish", Len: [2]float64{8, 10}, Height: 0.6, Top: 0.2, Peak: 0.45, Ped: 0.2,
		Body: []string{"silver"}, Accent: []string{"glow cyan"}, Pattern: "photophores",
		Tail: "fork", TailLen: 0.35, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.1, 0.6}, Speed: 8, Group: [2]int{2, 4}, School: true},
	{Name: "bristlemouth", Len: [2]float64{7, 8}, Height: 0.2, Top: 0.5, Peak: 0.3, Ped: 0.35,
		Body: []string{"lava"}, Accent: []string{"glow green"}, Pattern: "photophores",
		Tail: "fork", TailLen: 0.35, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.15, 0.85}, Speed: 9, Group: [2]int{2, 5}, School: true},
	{Name: "lanternshark", Len: [2]float64{16, 20}, Height: 0.22, Top: 0.5, Peak: 0.3, Ped: 0.25,
		Body: []string{"slate"}, Accent: []string{"glow cyan"}, Pattern: "glowbelly",
		Tail: "fork", TailLen: 0.4, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.3, 0.8}, Speed: 9, Group: [2]int{1, 1}, Star: true},
	{Name: "barreleye", Len: [2]float64{11, 13}, Height: 0.35, Top: 0.55, Peak: 0.35, Ped: 0.3,
		Body: []string{"stone"}, Accent: []string{"glow green"}, Pattern: "head",
		Tail: "fan", TailLen: 0.3, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.3, 0.7}, Speed: 4, Group: [2]int{1, 1}, Star: true},
	find(Deep, "blobfish"),

	// rare and big
	{Name: "oarfish", Len: [2]float64{50, 58}, Height: 0.08, Top: 0.5, Peak: 0.2, Ped: 0.6,
		Body: []string{"silver"}, Fins: []string{"red"}, Pattern: "",
		Tail: "fan", TailLen: 0.06, Dorsal: "crest", Anal: "",
		Zone: [2]float64{0.2, 0.7}, Speed: 5, Group: [2]int{1, 1}, Rare: true},
}

// Deep is the cast of the deep sea, down where no sunlight reaches: dark,
// fanged hunters carrying their own lights.
var Deep = []*Species{
	{Name: "anglerfish", Len: [2]float64{14, 18}, Height: 0.75, Top: 0.45, Peak: 0.4, Ped: 0.25,
		Body: []string{"lava"}, Accent: []string{"glow cyan"}, Pattern: "",
		Tail: "fan", TailLen: 0.25, Dorsal: "small", Anal: "small", Lure: "head", Teeth: true,
		Zone: [2]float64{0.4, 0.9}, Speed: 3, Group: [2]int{1, 1}, Star: true},
	{Name: "viperfish", Len: [2]float64{16, 20}, Height: 0.2, Top: 0.5, Peak: 0.25, Ped: 0.35,
		Body: []string{"cobalt"}, Accent: []string{"glow cyan"}, Pattern: "photophores",
		Tail: "fork", TailLen: 0.3, Dorsal: "small", Anal: "small", Teeth: true,
		Zone: [2]float64{0.2, 0.8}, Speed: 8, Group: [2]int{1, 2}, Star: true},
	{Name: "dragonfish", Len: [2]float64{14, 18}, Height: 0.18, Top: 0.5, Peak: 0.3, Ped: 0.4,
		Body: []string{"lava"}, Accent: []string{"glow green"}, Pattern: "photophores",
		Tail: "fan", TailLen: 0.25, Dorsal: "back", Anal: "back", Lure: "chin", Teeth: true,
		Zone: [2]float64{0.2, 0.8}, Speed: 7, Group: [2]int{1, 1}, Star: true},
	{Name: "rattail", Len: [2]float64{18, 22}, Height: 0.35, Top: 0.5, Peak: 0.18, Ped: 0.05,
		Body: []string{"stone", "pumice"}, Pattern: "",
		Tail: "fan", TailLen: 0.05, Dorsal: "tall", Anal: "long",
		Zone: [2]float64{0.95, 1}, Speed: 4, Group: [2]int{1, 2}, Bottom: true},
	// The blobfish hovers just off the bottom, barely moving, letting food come to it.
	{Name: "blobfish", Len: [2]float64{15, 18}, Height: 0.72, Top: 0.55, Peak: 0.28, Ped: 0.12,
		Body: []string{"blob pink"}, Pattern: "blob", Face: "blob",
		Tail: "fan", TailLen: 0.28, Dorsal: "", Anal: "",
		Zone: [2]float64{0.86, 0.97}, Speed: 2, Group: [2]int{1, 1}, Home: 45},
	{Name: "deep bristlemouth", Len: [2]float64{7, 8}, Height: 0.2, Top: 0.5, Peak: 0.3, Ped: 0.35,
		Body: []string{"lava"}, Accent: []string{"glow cyan"}, Pattern: "photophores",
		Tail: "fork", TailLen: 0.35, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.15, 0.85}, Speed: 8, Group: [2]int{2, 5}, School: true},
	{Name: "blackdevil", Len: [2]float64{9, 11}, Height: 0.6, Top: 0.45, Peak: 0.4, Ped: 0.25,
		Body: []string{"burgundy"}, Accent: []string{"glow green"}, Pattern: "",
		Tail: "fan", TailLen: 0.3, Dorsal: "small", Anal: "small", Lure: "head", Teeth: true,
		Zone: [2]float64{0.3, 0.85}, Speed: 3, Group: [2]int{1, 2}},

	// rare and big
	{Name: "gulper eel", Len: [2]float64{40, 48}, Height: 0.1, Top: 0.5, Peak: 0.08, Ped: 0.3,
		Body: []string{"lava"}, Accent: []string{"glow cyan"}, Pattern: "glowtail",
		Tail: "fan", TailLen: 0.05, Dorsal: "", Anal: "",
		Zone: [2]float64{0.2, 0.8}, Speed: 4, Group: [2]int{1, 1}, Rare: true},
}

// KelpForest is the cast of a California kelp forest.
var KelpForest = []*Species{
	{Name: "garibaldi", Len: [2]float64{16, 20}, Height: 0.6, Top: 0.5, Peak: 0.4, Ped: 0.3,
		Body: []string{"orange", "persimmon"}, Pattern: "",
		Tail: "fan", TailLen: 0.3, Dorsal: "long", Anal: "long",
		Zone: [2]float64{0.4, 0.9}, Speed: 8, Group: [2]int{1, 1}, Home: 50, Star: true},
	{Name: "señorita", Len: [2]float64{12, 15}, Height: 0.3, Top: 0.5, Peak: 0.35, Ped: 0.35,
		Body: []string{"yellow", "gold"}, Accent: []string{"matte black"}, Pattern: "",
		Tail: "fan", TailLen: 0.3, Dorsal: "low", Anal: "small",
		Zone: [2]float64{0.2, 0.7}, Speed: 13, Group: [2]int{4, 7}, School: true},
	{Name: "blacksmith", Len: [2]float64{11, 13}, Height: 0.45, Top: 0.5, Peak: 0.4, Ped: 0.3,
		Body: []string{"namako", "slate"}, Accent: []string{"matte black"}, Pattern: "spots",
		Tail: "fork", TailLen: 0.4, Dorsal: "long", Anal: "small",
		Zone: [2]float64{0.15, 0.6}, Speed: 12, Group: [2]int{4, 8}, School: true},
	{Name: "kelp bass", Len: [2]float64{16, 20}, Height: 0.35, Top: 0.5, Peak: 0.4, Ped: 0.3,
		Body: []string{"olive green"}, Accent: []string{"pumice"}, Pattern: "spots",
		Tail: "fan", TailLen: 0.3, Dorsal: "tall", Anal: "small",
		Zone: [2]float64{0.3, 0.85}, Speed: 10, Group: [2]int{1, 2}},
	{Name: "california sheephead", Len: [2]float64{20, 24}, Height: 0.4, Top: 0.5, Peak: 0.4, Ped: 0.3,
		Body: []string{"crimson", "coral"}, Accent: []string{"matte black"}, Pattern: "head",
		Tail: "fan", TailLen: 0.3, Dorsal: "long", Anal: "long",
		Zone: [2]float64{0.5, 0.95}, Speed: 7, Group: [2]int{1, 1}, Star: true},
	{Name: "kelp rockfish", Len: [2]float64{14, 17}, Height: 0.4, Top: 0.5, Peak: 0.35, Ped: 0.3,
		Body: []string{"elm bark", "ochre"}, Accent: []string{"dark leaf"}, Pattern: "blotch",
		Tail: "fan", TailLen: 0.3, Dorsal: "tall", Anal: "small",
		Zone: [2]float64{0.6, 0.95}, Speed: 4, Group: [2]int{1, 2}, Home: 30},

	// rare and big
	{Name: "giant sea bass", Len: [2]float64{44, 52}, Height: 0.38, Top: 0.5, Peak: 0.4, Ped: 0.3,
		Body: []string{"slate", "basalt"}, Accent: []string{"matte black"}, Pattern: "spots",
		Tail: "fan", TailLen: 0.25, Dorsal: "long", Anal: "small",
		Zone: [2]float64{0.4, 0.85}, Speed: 5, Group: [2]int{1, 1}, Rare: true},
}

// Blackwater is the cast of an Amazon blackwater stream, tea-dark with
// tannins from the flooded forest: tetras and cichlids, and the old
// favorites of fish keepers that come from here.
var Blackwater = []*Species{
	find(Freshwater, "cardinal tetra"), find(Freshwater, "rummy-nose tetra"), find(Freshwater, "hatchetfish"),
	find(Freshwater, "corydoras"), find(Freshwater, "angelfish"),
	{Name: "pencilfish", Len: [2]float64{10, 12}, Height: 0.27, Top: 0.5, Peak: 0.35, Ped: 0.35,
		Body: []string{"ochre", "cream leaf"}, Accent: []string{"matte black"}, Pattern: "stripe",
		Tail: "fork", TailLen: 0.38, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.1, 0.5}, Speed: 9, Group: [2]int{3, 6}, School: true},
	{Name: "apistogramma", Len: [2]float64{10, 12}, Height: 0.4, Top: 0.5, Peak: 0.38, Ped: 0.3,
		Body: []string{"yellow", "ochre"}, Accent: []string{"cobalt", "red"}, Pattern: "diagonal",
		Tail: "fan", TailLen: 0.35, Dorsal: "tall", Anal: "small",
		Zone: [2]float64{0.8, 0.98}, Speed: 5, Group: [2]int{1, 2}, Home: 30, Star: true},
	{Name: "wild discus", Len: [2]float64{20, 26}, Height: 0.95, Top: 0.5, Peak: 0.45, Ped: 0.12,
		Body: []string{"ochre", "coral", "copper"}, Accent: []string{"neon blue"}, Pattern: "wavy",
		Tail: "fan", TailLen: 0.22, Dorsal: "long", Anal: "long",
		Zone: [2]float64{0.3, 0.7}, Speed: 6, Group: [2]int{1, 2}, Star: true},

	// rare and big
	find(Freshwater, "silver arowana"),
	{Name: "black ghost knifefish", Len: [2]float64{30, 36}, Height: 0.18, Top: 0.5, Peak: 0.3, Ped: 0.5,
		Body: []string{"matte black"}, Pattern: "",
		Tail: "fan", TailLen: 0.1, Dorsal: "", Anal: "long",
		Zone: [2]float64{0.7, 0.95}, Speed: 4, Group: [2]int{1, 1}, Rare: true},
}

// UnderIce is the cast under polar sea ice: pale, slow, cold-water fish.
var UnderIce = []*Species{
	{Name: "icefish", Len: [2]float64{18, 22}, Height: 0.2, Top: 0.5, Peak: 0.3, Ped: 0.3,
		Body: []string{"porcelain", "pumice"}, Pattern: "",
		Tail: "fan", TailLen: 0.25, Dorsal: "tall", Anal: "long",
		Zone: [2]float64{0.4, 0.9}, Speed: 5, Group: [2]int{1, 2}, Star: true},
	{Name: "arctic char", Len: [2]float64{18, 22}, Height: 0.3, Top: 0.5, Peak: 0.4, Ped: 0.3,
		Body: []string{"namako", "slate"}, Accent: []string{"coral", "persimmon"}, Pattern: "spots",
		Tail: "fork", TailLen: 0.3, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.2, 0.7}, Speed: 11, Group: [2]int{1, 2}, Star: true},
	{Name: "polar cod", Len: [2]float64{10, 12}, Height: 0.32, Top: 0.5, Peak: 0.35, Ped: 0.3,
		Body: []string{"silver"}, Pattern: "",
		Tail: "fork", TailLen: 0.35, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.1, 0.5}, Speed: 13, Group: [2]int{5, 8}, School: true},
	{Name: "sculpin", Len: [2]float64{11, 14}, Height: 0.35, Top: 0.6, Peak: 0.25, Ped: 0.35,
		Body: []string{"stone", "ochre"}, Accent: []string{"matte black"}, Pattern: "blotch",
		Tail: "fan", TailLen: 0.3, Dorsal: "tall", Anal: "small",
		Zone: [2]float64{0.95, 1}, Speed: 3, Group: [2]int{1, 2}, Bottom: true, Home: 25},
	{Name: "lumpsucker", Len: [2]float64{8, 10}, Height: 0.75, Top: 0.5, Peak: 0.45, Ped: 0.3,
		Body: []string{"spring green", "ochre", "coral"}, Pattern: "",
		Tail: "fan", TailLen: 0.2, Dorsal: "low", Anal: "small",
		Zone: [2]float64{0.7, 0.95}, Speed: 3, Group: [2]int{1, 1}, Home: 20},

	// rare and big
	{Name: "greenland shark", Len: [2]float64{48, 56}, Height: 0.2, Top: 0.5, Peak: 0.35, Ped: 0.25,
		Body: []string{"slate", "stone"}, Pattern: "",
		Tail: "fork", TailLen: 0.3, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.5, 0.9}, Speed: 3, Group: [2]int{1, 1}, Rare: true},
	{Name: "wolffish", Len: [2]float64{30, 36}, Height: 0.24, Top: 0.5, Peak: 0.3, Ped: 0.4,
		Body: []string{"stone", "slate"}, Accent: []string{"namako"}, Pattern: "bands",
		Tail: "fan", TailLen: 0.15, Dorsal: "crest", Anal: "long",
		Zone: [2]float64{0.85, 1}, Speed: 3, Group: [2]int{1, 1}, Bottom: true, Rare: true, Teeth: true},
}

// Shipwreck is the cast that moves into a sunken ship.
var Shipwreck = []*Species{
	{Name: "glassy sweeper", Len: [2]float64{10, 12}, Height: 0.4, Top: 0.5, Peak: 0.35, Ped: 0.3,
		Body: []string{"copper", "silver"}, Pattern: "",
		Tail: "fork", TailLen: 0.38, Dorsal: "small", Anal: "long",
		Zone: [2]float64{0.4, 0.8}, Speed: 10, Group: [2]int{5, 8}, School: true},
	{Name: "sergeant major", Len: [2]float64{11, 13}, Height: 0.5, Top: 0.5, Peak: 0.4, Ped: 0.3,
		Body: []string{"yellow", "pumice"}, Accent: []string{"matte black"}, Pattern: "bars",
		Tail: "fork", TailLen: 0.4, Dorsal: "long", Anal: "small",
		Zone: [2]float64{0.2, 0.6}, Speed: 12, Group: [2]int{3, 6}, School: true},
	{Name: "red snapper", Len: [2]float64{18, 22}, Height: 0.4, Top: 0.5, Peak: 0.4, Ped: 0.3,
		Body: []string{"red", "coral"}, Pattern: "",
		Tail: "fork", TailLen: 0.35, Dorsal: "long", Anal: "small",
		Zone: [2]float64{0.3, 0.8}, Speed: 11, Group: [2]int{1, 3}, Star: true},
	{Name: "barracuda", Len: [2]float64{30, 36}, Height: 0.14, Top: 0.5, Peak: 0.4, Ped: 0.3,
		Body: []string{"silver"}, Accent: []string{"slate"}, Pattern: "bars",
		Tail: "fork", TailLen: 0.3, Dorsal: "small", Anal: "small",
		Zone: [2]float64{0.1, 0.5}, Speed: 9, Group: [2]int{1, 1}, Star: true, Teeth: true},
	{Name: "french angelfish", Len: [2]float64{16, 20}, Height: 0.85, Top: 0.5, Peak: 0.4, Ped: 0.2,
		Body: []string{"matte black"}, Accent: []string{"yellow"}, Pattern: "spots",
		Tail: "fan", TailLen: 0.3, Dorsal: "long", Anal: "long",
		Zone: [2]float64{0.3, 0.8}, Speed: 8, Group: [2]int{1, 2}, Star: true},
	{Name: "moray", Len: [2]float64{28, 34}, Height: 0.12, Top: 0.5, Peak: 0.3, Ped: 0.6,
		Body: []string{"olive green", "ochre"}, Accent: []string{"matte black"}, Pattern: "spots",
		Tail: "fan", TailLen: 0.08, Dorsal: "crest", Anal: "long",
		Zone: [2]float64{0.92, 1}, Speed: 3, Group: [2]int{1, 1}, Bottom: true, Home: 20, Teeth: true},

	// rare and big
	{Name: "goliath grouper", Len: [2]float64{44, 52}, Height: 0.42, Top: 0.5, Peak: 0.4, Ped: 0.3,
		Body: []string{"olive green", "elm bark"}, Accent: []string{"matte black"}, Pattern: "blotch",
		Tail: "fan", TailLen: 0.25, Dorsal: "long", Anal: "small",
		Zone: [2]float64{0.5, 0.9}, Speed: 4, Group: [2]int{1, 1}, Rare: true},
}

// Casts is every theme's cast.
var Casts = map[string][]*Species{
	"fresh": Freshwater, "blackwater": Blackwater, "reef": Reef, "kelp": KelpForest,
	"wreck": Shipwreck, "ice": UnderIce, "twilight": Twilight, "deep": Deep,
}

// Cast is the species list for a theme.
func Cast(theme string) []*Species {
	if c, ok := Casts[theme]; ok {
		return c
	}
	return Freshwater
}

// find is the species called name in cast, for casts that share fish.
func find(cast []*Species, name string) *Species {
	for _, s := range cast {
		if s.Name == name {
			return s
		}
	}
	panic("art: no fish called " + name)
}

// Genome is one look within a species: a size and a set of colors.
type Genome struct {
	*Species
	L, H                                  float64
	Body, Accent, Accent2, Fin, TailColor uint8
}

func NewGenome(r *rand.Rand, s *Species) Genome {
	g := Genome{Species: s, L: between(r, s.Len[0], s.Len[1])}
	g.H = g.L * s.Height
	g.Body = pick(r, s.Body...)
	g.Fin = g.Body
	if s.Fins != nil {
		g.Fin = pick(r, s.Fins...)
	}
	if s.Accent != nil {
		g.Accent = pick(r, s.Accent...)
	}
	if s.Accent2 != nil {
		g.Accent2 = pick(r, s.Accent2...)
	}
	g.TailColor = g.Fin
	if s.TailFins != nil {
		g.TailColor = pick(r, s.TailFins...)
	}
	if s.Pattern == "spots" && s.Fins != nil {
		g.Accent = g.Fin // guppies wear their tail color as spots
	}
	return g
}

// Frames returns the fish's sprites: swim frames 0–3 facing right, 4–7
// facing left, then 8 and 9, the turning fish seen end-on facing right and
// left. Each sprite's root is the middle of the body.
func (g Genome) Frames() []Sprite {
	var out []Sprite
	for _, dir := range []float64{1, -1} {
		for f := range 4 {
			out = append(out, g.draw(dir, float64(f)*math.Pi/2, 1))
		}
	}
	return append(out, g.draw(1, 0, 0.45), g.draw(-1, 0, 0.45))
}

func smooth(a, b, t float64) float64 {
	t = min(1, max(0, (t-a)/(b-a)))
	return t * t * (3 - 2*t)
}

// draw paints the fish facing dir (+1 right) at beat radians into a tail beat,
// and its body foreshortened to squash of its length while it turns.
func (g Genome) draw(dir, beat, squash float64) Sprite {
	wag := math.Sin(beat) // how far the tail is swung, −1…1
	L, H := g.L*squash, g.H
	tail := g.L * g.TailLen * (0.4 + 0.6*squash)
	up, down := H*0.7+2, H*0.9+2
	switch g.Dorsal {
	case "sail":
		up = H * 1.2
	}
	if g.Anal == "sail" {
		down = max(down, H*1.2)
	}
	switch g.Pelvic {
	case "threads":
		down = H * 1.6
	case "feelers":
		down = H * 1.2
	}
	W, Hc := int(L+tail*1.3)+10, int(H+up+down)+10
	c := canvas.New(W, Hc)
	ox, oy := tail*1.3+5, up+H*g.Top+5 // canvas position of the tail base on the midline, facing right
	X := func(x float64) float64 {
		if dir > 0 {
			return ox + x
		}
		return float64(W) - ox - x
	}
	k := math.Log(0.5) / math.Log(g.Peak)
	prof := func(t float64) float64 {
		return math.Pow(math.Max(0, math.Sin(math.Pi*math.Pow(t, k))), 0.6) + g.Ped*smooth(0.6, 1, t)
	}
	top := func(t float64) float64 { return H * g.Top * prof(t) }
	bot := func(t float64) float64 { return H * (1 - g.Top) * prof(t) }
	ray := func(x0, y0, x1, y1, r float64, mat uint8, depth int8) {
		canvas.Tube(c, []canvas.P{{X: X(x0), Y: oy + y0, R: r}, {X: X(x1), Y: oy + y1, R: r * 0.8}}, mat, depth)
	}
	fin := g.Fin
	// Silver fish have clear fins; colorful fish keep their color, with lighter rays.
	clear := g.Body == palette.ID("silver")
	finFill, finRay, alpha := palette.Base, palette.Light, uint8(235)
	if clear {
		finFill, finRay, alpha = palette.Highlight, palette.Light, 185
	}

	// Fins are filled shapes with rays drawn across them; they end up
	// see-through (finAlpha) so the water shows behind them.
	finShape := func(base, tips [][2]float64, fin uint8) {
		poly := make([][2]float64, 0, 2*len(base))
		for _, p := range base {
			poly = append(poly, [2]float64{X(p[0]), oy + p[1]})
		}
		for i := len(tips) - 1; i >= 0; i-- {
			poly = append(poly, [2]float64{X(tips[i][0]), oy + tips[i][1]})
		}
		x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
		for _, p := range poly {
			x0, y0, x1, y1 = min(x0, p[0]), min(y0, p[1]), max(x1, p[0]), max(y1, p[1])
		}
		for y := int(y0); y <= int(y1); y++ {
			for x := int(x0); x <= int(x1); x++ {
				if inside(poly, float64(x)+0.5, float64(y)+0.5) {
					c.Set(x, y, fin, finFill, 0)
				}
			}
		}
		for i := 1; i < len(base); i += 3 { // fin rays, one flat tone
			bx, by, tx, ty := X(base[i][0]), oy+base[i][1], X(tips[i][0]), oy+tips[i][1]
			steps := int(max(math.Abs(tx-bx), math.Abs(ty-by))) + 1
			for k := 0; k <= steps; k++ {
				f := float64(k) / float64(steps)
				if x, y := int(bx+(tx-bx)*f), int(by+(ty-by)*f); c.Filled(x, y) {
					c.Set(x, y, fin, finRay, 1)
				}
			}
		}
	}

	// tail: a fan from the tail stalk, swung by wag
	ped := top(1) + bot(1)
	swing := wag * 0.28
	if g.Tail == "veil" {
		swing = wag * 0.4
	}
	var tb, tt [][2]float64
	n := int(max(6, tail*1.6))
	for i := 0; i <= n; i++ {
		u := float64(i)/float64(n)*2 - 1
		var a, l float64
		switch g.Tail {
		case "fork":
			a, l = u*0.65, tail*(0.45+0.55*math.Pow(math.Abs(u), 0.8))
		case "lyre":
			a, l = u*0.55, tail*(0.4+0.8*math.Pow(math.Abs(u), 3))
		case "veil":
			a, l = u*0.75+0.35, tail*(0.75+0.25*(1-math.Abs(u)))
		default: // fan
			a, l = u*0.7, tail*(1-0.15*u*u)
		}
		a += swing
		tb = append(tb, [2]float64{0.8, u * ped / 2})
		tt = append(tt, [2]float64{-math.Cos(a) * l, math.Sin(a) * l})
	}
	finShape(tb, tt, g.TailColor)

	// dorsal and anal fins rise from the back or belly and sweep toward the tail
	finRays := func(kind string, side float64) {
		// height runs from g0 to g1 of h along the fin; tips trail further back toward its rear
		var t0, t1, back, h, g0, g1 float64
		switch kind {
		case "small":
			t0, t1, back, h, g0, g1 = 0.38, 0.55, 0.15, 0.4, 1, 0.4
		case "tall":
			t0, t1, back, h, g0, g1 = 0.28, 0.42, 0.1, 0.6, 1, 0.2
		case "sail":
			t0, t1, back, h, g0, g1 = 0.15, 0.72, 0.55, 1, 0.25, 1
		case "long":
			t0, t1, back, h, g0, g1 = 0.35, 0.92, 0.3, 0.55, 0.8, 1
		case "low":
			t0, t1, back, h, g0, g1 = 0.3, 0.9, 0.15, 0.3, 1, 0.8
		case "crest": // the whole length of the back, like an oarfish's
			t0, t1, back, h, g0, g1 = 0.02, 0.92, 0.03, 0.9, 1, 0.8
		case "back": // set far back, like an arowana's
			t0, t1, back, h, g0, g1 = 0.72, 0.95, 0.15, 0.35, 0.8, 1
		default:
			return
		}
		if side > 0 && kind == "small" { // anal fins sit further back
			t0, t1 = t0+0.15, t1+0.15
		}
		var base, tips [][2]float64
		for t := t0; t <= t1+1e-9; t += 0.5 / g.L {
			u := (t - t0) / (t1 - t0)
			x := L * (1 - t)
			edge := -top(t) + 0.8
			if side > 0 {
				edge = bot(t) - 0.8
			}
			base = append(base, [2]float64{x, edge})
			tall := h * H * (g0 + (g1-g0)*u)
			if squash == 1 { // a soft wave rolls back along the fin with the tail beat, growing toward its trailing tip
				tall += 0.55 * min(1, tall/2) * smooth(0.15, 1, u) * math.Sin(1.5*math.Pi*u-beat)
			}
			tips = append(tips, [2]float64{x - back*g.L*squash*(0.3+0.7*u), edge + side*tall})
		}
		finShape(base, tips, fin)
	}
	finRays(g.Dorsal, -1)
	finRays(g.Anal, 1)

	// body: countershaded, dark back to pale belly, with the species pattern on top
	for py := range Hc {
		for px := range W {
			x := float64(px) + 0.5 - ox
			if dir < 0 {
				x = float64(W) - float64(px) - 0.5 - ox
			}
			t := 1 - x/L
			if t < 0 || t > 1 {
				continue
			}
			y := float64(py) + 0.5 - oy
			tp, bt := top(t), bot(t)
			if y < -tp || y > bt {
				continue
			}
			v := y / bt
			if y < 0 {
				v = y / tp
			}
			slot := palette.Highlight
			switch {
			case v < -0.55:
				slot = palette.Shade
			case v < 0.15:
				slot = palette.Base
			case v < 0.6:
				slot = palette.Light
			}
			mat, slot := g.pattern(t, v, x/squash, y, slot)
			c.Set(px, py, mat, slot, 2)
		}
	}

	// a darker rim where the body meets its fins, so the two read apart
	for py := range Hc {
		for px := range W {
			i := py*W + px
			if c.Depth[i] != 2 || c.Slot[i] == 0 {
				continue
			}
			body := func(x, y int) bool { return c.In(x, y) && c.Depth[y*W+x] == 2 && c.Slot[y*W+x] != 0 }
			switch {
			case !body(px, py-1):
				c.Restyle(px, py, palette.Shade)
			case !body(px, py+1):
				c.Restyle(px, py, palette.Deep)
			}
		}
	}

	// pelvic threads and feelers hang in front of the body
	switch g.Pelvic {
	case "threads":
		for _, dx := range []float64{0, 1.2} {
			x := L*0.62 + dx
			ray(x, bot(0.38)-0.5, x-0.25*g.L, bot(0.38)+H*0.95, 0.55, fin, 3)
		}
	case "feelers":
		x := L * 0.66
		ray(x, bot(0.34)-0.5, x-0.55*g.L, bot(0.34)+H*0.7, 0.5, fin, 3)
	}

	// a glowing lure on a stalk over the head, or a barbel hanging from the chin
	switch g.Lure {
	case "head":
		base := -top(0.12)
		tip := [2]float64{L * 1.05, base - H*0.55}
		ray(L*0.82, base, tip[0], tip[1], 0.5, g.Body, 3)
		c.Set(int(X(tip[0])), int(oy+tip[1]), g.Accent, palette.Highlight, 5)
		c.Set(int(X(tip[0])), int(oy+tip[1])-1, g.Accent, palette.Light, 5)
	case "chin":
		base := bot(0.1)
		tip := [2]float64{L * 0.8, base + H*0.9}
		ray(L*0.92, base, tip[0], tip[1], 0.5, g.Body, 3)
		c.Set(int(X(tip[0])), int(oy+tip[1]), g.Accent, palette.Highlight, 5)
	}
	if g.Teeth { // fangs along the front of the mouth
		for k := 0; k < 3; k++ {
			c.Set(int(X(L*(0.94-0.05*float64(k)))), int(oy+bot(0.06)*0.2)+k%2, palette.ID("crackle white"), palette.Highlight, 5)
		}
	}

	if g.Face == "blob" { // a big soft nose sagging past the chin, over a wide glum mouth
		nx, ny, ax, ay := L*0.92, H*0.22, H*0.27+0.8, H*0.3+0.8
		for py := int(oy + ny - ay - 1); py <= int(oy+ny+ay+1); py++ {
			for px := int(X(nx) - ax - 1); px <= int(X(nx)+ax+1); px++ {
				dx, dy := (float64(px)+0.5-X(nx))/ax*dir, (float64(py)+0.5-oy-ny)/ay
				d := dx*dx + dy*dy
				if d > 1 {
					continue
				}
				slot := palette.Base
				switch {
				case dx > -0.1 && dx < 0.4 && dy > -0.75 && dy < -0.4:
					slot = palette.Highlight // a wet shine
				case dy < -0.2 && dx > -0.5:
					slot = palette.Light
				case dy > 0.55 || d > 0.75 && dx < 0:
					slot = palette.Shade
				}
				c.Set(px, py, g.Body, slot, 3)
			}
		}
		for x := L * 0.58; x <= nx-ax*0.6; x += 0.5 { // the mouth, its corner turned down
			u := (nx - ax*0.6 - x) / (nx - ax*0.6 - L*0.58)
			y := min(ny+ay*0.45+u*u*2.4, bot(1-x/L)-2)
			c.Set(int(X(x)), int(oy+y), g.Body, palette.Outline, 4)
		}
	}

	// eye: dark, with a glint on bigger fish
	ex, ey := int(X(L*0.86)), int(oy-top(0.14)*0.3)
	if g.Face == "blob" {
		ex, ey = int(X(L*0.74)), int(oy-top(0.22)*0.45)
	}
	c.Set(ex, ey, g.Body, palette.Outline, 4)
	if g.L >= 13 && squash == 1 {
		c.Set(ex-1, ey, g.Body, palette.Outline, 4)
		c.Set(ex-1, ey-1, palette.ID("porcelain"), palette.Highlight, 4)
		c.Set(ex, ey-1, g.Body, palette.Outline, 4)
	}

	canvas.Outline(c)
	for i, d := range c.Depth {
		if c.Slot[i] != 0 && d <= 1 {
			c.Px[i].A = alpha
		}
	}
	out, x0, y0 := c.Crop()
	return Sprite{C: out, RootX: int(X(L/2)) - x0, RootY: int(oy) - y0}
}

// pattern returns the material and slot of body pixel (t, v): t runs nose 0 …
// tail 1, v runs back −1 … belly 1, and (x, y) are body pixels for spots.
func (g Genome) pattern(t, v, x, y float64, slot uint8) (uint8, uint8) {
	switch g.Pattern {
	case "neon", "cardinal":
		if v > -0.45 && v < -0.02 && t > 0.12 && t < 0.82 {
			if math.Abs(v+0.24) < 0.12 {
				return g.Accent, palette.Highlight
			}
			return g.Accent, palette.Light
		}
		if v > 0.05 && (t > 0.5 || g.Pattern == "cardinal" && t > 0.14) {
			return g.Accent2, slot
		}
	case "bars":
		for _, c := range []float64{0.17, 0.45, 0.72} {
			if math.Abs(t-c) < 0.05 {
				return g.Accent, palette.Base
			}
		}
	case "spots":
		if t > 0.2 && hashXY(int(x), int(y)) < 0.2 && (g.Fins == nil || t > 0.55) {
			return g.Accent, palette.Base
		}
	case "wedge":
		if t > 0.42 && t < 0.88 && math.Abs(v-0.05) < (0.88-t)/0.46*0.75 {
			return g.Accent, palette.Base
		}
	case "clown": // three white bars edged in black
		for _, c := range []float64{0.17, 0.5, 0.86} {
			switch d := math.Abs(t - c); {
			case d < 0.045:
				return g.Accent, palette.Highlight
			case d < 0.07:
				return g.Accent2, palette.Base
			}
		}
	case "palette": // the blue tang's black loop along the upper body
		if v < -0.1 && v > -0.75 && t > 0.15 && t < 0.85 && !(v > -0.5 && t > 0.35 && t < 0.7) {
			return g.Accent, palette.Base
		}
	case "stripes": // horizontal stripes along the body
		if t > 0.1 && math.Mod((v+1)*3, 1) < 0.38 {
			return g.Accent, palette.Base
		}
	case "bands": // many narrow vertical bands
		if t > 0.08 && math.Mod(t*9, 1) < 0.38 {
			return g.Accent, palette.Base
		}
	case "bars3": // three thick bands, the clown loach's
		for _, c := range []float64{0.18, 0.5, 0.8} {
			if math.Abs(t-c) < 0.07 {
				return g.Accent, palette.Base
			}
		}
	case "head":
		if t < 0.22 {
			return g.Accent, slot
		}
	case "wavy": // the discus's wavy lines
		if t > 0.08 && math.Mod((v+1)*4+0.3*math.Sin(t*16), 1) < 0.3 {
			return g.Accent, palette.Light
		}
	case "blotch": // the oscar's marbling
		if t > 0.15 && valueNoise2(7, x/3, y/3) > 0.2 {
			return g.Accent, palette.Base
		}
	case "idol": // two black bands and a yellow tail end
		switch {
		case t > 0.15 && t < 0.33, t > 0.55 && t < 0.72:
			return g.Accent, palette.Base
		case t >= 0.72:
			return g.Accent2, slot
		}
	case "photophores": // a row of glowing dots along the belly
		if t > 0.12 && t < 0.88 && math.Abs(v-0.55) < 0.18 && int(x)%3 == 0 {
			return g.Accent, palette.Highlight
		}
	case "glowbelly":
		if v > 0.35 && t > 0.1 {
			return g.Accent, palette.Base
		}
	case "blob": // soft, jelly-like skin, glossy on top, blotched paler and darker
		switch n := valueNoise2(11, x/2.5, y/2.5); {
		case v < -0.3 && v > -0.6 && t > 0.2 && t < 0.4:
			return g.Body, palette.Highlight
		case n > 0.3 && v > -0.6:
			return g.Body, palette.Light
		case n < -0.45:
			return g.Body, palette.Shade
		}
	case "glowtail":
		if t > 0.88 {
			return g.Accent, palette.Highlight
		}
	case "twotone":
		if t > 0.5+0.1*v {
			return g.Accent, slot
		}
	case "stripe":
		if math.Abs(v) < 0.25 && t > 0.05 {
			return g.Accent, palette.Base
		}
	case "diagonal":
		if math.Mod(math.Abs(x*0.7+y)+100, 4.5) < 1.4 && t > 0.15 {
			return g.Accent, slot
		}
	}
	return g.Body, slot
}

// hashXY is a fixed pseudo-random value in [0, 1) per pixel, so spots stay
// put from frame to frame.
func hashXY(x, y int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ h>>13) * 1274126177
	return float64(h^h>>16) / float64(1<<32)
}
