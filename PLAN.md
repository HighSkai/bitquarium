# Bitquarium build plan

A 16-bit pixel-art aquarium that lives in the Windows tray (the `^` overflow by the clock).
When the PC goes idle, or you click the tray icon, every monitor turns into one long fish tank:
sand, rocks, swaying plants, bubbles and fish that swim from one screen to the next.
`Esc` closes it and Bitquarium goes back to the tray.

Everything is generated in code from a seed, with no image files, in the same style as
[bitsai](https://github.com/HighSkai/bitsai): hue-shifted 7-slot color ramps, top-left light,
a dark outline on the bottom and right edges, and pixel cleanup passes.

## Decisions

| Question | Decision | Why |
| --- | --- | --- |
| Language | **Go** | bitsai's `palette` and `canvas` packages give Bitquarium the same look for free. |
| Drawing | **Ebitengine v2.10** (`github.com/hajimehoshi/ebiten/v2`) | Pure Go on Windows (no cgo), GPU scaling, made for pixel art. |
| Tray | **`fyne.io/systray` v1.12** | Native tray icon, submenus, checkboxes and left-click (`SetOnTapped`). |
| Windows calls | **`golang.org/x/sys/windows`** | Idle time, fullscreen check, job objects, registry. No other dependencies. |
| Tank type | **Freshwater or reef, picked at random each launch** | Your choice. The tray can also lock it to one. |
| Closing | **`Esc` only** | Other keys and the mouse don't close it, so it can run as decor. A click feeds the fish. |
| Repo | **Public, MIT** (same as bitsai) | Public lets the auto-updater read GitHub Releases. |

## How it stays at zero cost in the background

Bitquarium is two exes that sit in the same folder:

- **`bitquarium.exe`** is the tray, and the only thing running in the background. It shows the tray icon and menu,
  saves settings, and checks idle time once every 10 seconds. That check is a single Windows call.
  It has no window, no render loop and no GPU use.
- **`bitquarium-scene.exe`** is a pane: it draws the aquarium on one monitor. The tray starts one pane
  per monitor. When you press `Esc` the panes exit, so Windows takes back all their memory and GPU.
  Nothing has to be cleaned up by hand.

They are separate exes because Ebitengine sets up graphics as soon as it loads, even if it never opens a window.
In one exe that cost the tray 56 MB and a high-resolution system timer.

Measured in milestone 1 on a 2880×1800 laptop screen:

| State | CPU | RAM (Task Manager) | GPU |
| --- | --- | --- | --- |
| Tray only | 0 ms in 60 s | 3.2 MB | none |
| Aquarium open | 1.2–13% of one core per monitor (see below) | 50–66 MB per monitor | small (412×258 canvas scaled 7×) |
| After `Esc` | same as tray only | same as tray only | none |

Panes draw at 30 fps: they keep the last frame on screen and skip every other one.

Milestone 4 measured a full tank (Lots of fish, Dense plants, Lots of bubbles). Bitquarium's own code is under 1% of
a pane's time; the rest is DirectX presenting frames. That cost swings between 1.2% and 13% of a core from run to run
depending on what else the GPU is doing, and an empty tank swings across the same range. Memory is mostly the eight
pre-drawn sway frames of each scenery layer; a layer where nothing sways is stored once.

## Multi-monitor: one tank across all screens

Ebitengine opens one window per process. So each monitor gets its own pane process, and the panes stay in step
without talking to each other:

1. The tray picks a **seed** and a **start time**, and starts one pane per monitor with
   `bitquarium-scene.exe --monitor i --seed S --start T`.
2. Every pane builds the **whole** tank from the seed. Generation is deterministic: seeded PCG,
   no map iteration, no goroutines in the simulation.
3. Every pane steps the same fixed 60 Hz simulation to tick `(now − T) / dt`. Same binary, same seed,
   same tick count gives the same fish positions in every pane, so a fish leaving the right edge of
   screen 1 shows up on the left edge of screen 2.
4. Each pane draws only its own slice of the world.

**World layout.** Monitors are sorted left to right by their Windows desktop position (`EnumDisplayMonitors`;
every pane gets the same list). Each pane finds its own monitor with `MonitorFromWindow` and places itself in that list.
World width is the sum of the pane widths. Fish depth is stored as 0 (surface) to 1 (floor), so a fish keeps its depth
when it crosses onto a taller or shorter screen. The sand line continues across the bezels.

`shortcut:` monitors stacked on top of each other are treated as if they sat side by side. Upgrade if someone stacks screens.

**Pixel size.** Each pane uses a whole-number scale `s = round(physicalHeight / 270)`: 1080p → 4×, 1440p → 5×, 4K → 8×.
Its canvas is `ceil(W/s) × ceil(H/s)`, so pixels are about the same size on every screen.
A `FinalScreenDrawer` scales the canvas up with `FilterNearest` so the pixels stay sharp.

**Closing.** While the aquarium is open, the tray holds `Esc` as a global hotkey and closes every pane when it fires.
This is needed because Windows won't give keyboard focus to a window started in the background, and the idle launch
always starts that way. Panes are always-on-top for the same reason, so they cover the screen without needing focus.
If any pane exits, the tray ends the rest. All panes are in a Windows **job object** with kill-on-close,
so they also exit if the tray crashes.

**Feeding.** Moving the mouse shows the pointer (it hides again after 3 s still), and a left click drops 2–4 flakes
there. Every pane runs its own copy of the world, so a click is appended to `%TEMP%itquarium-feed-<start>.txt` for a
tick 9 ticks ahead; each pane reads that file and feeds its world at that tick, and a pane that rebuilds replays them all.
Flakes sink to the sand and rot after 40 s. Each fish dashes for its nearest flake at about five times its cruise speed,
eats it on reaching it, and goes back to what it was doing once none are left.

**Sleep / resume.** If a pane falls more than 5 s behind its clock (because the PC slept), it exits with code 3.
The tray then restarts every pane with the same seed and a new start time, instead of making each pane replay hours of ticks.

## Idle launch rules

Every 10 seconds the tray:

1. Reads idle time with `GetLastInputInfo`.
2. If idle time ≥ the setting and no aquarium is open, it calls `SHQueryUserNotificationState`. It launches only when the
   answer is `QUNS_ACCEPTS_NOTIFICATIONS` or `QUNS_QUIET_TIME`. This one call skips launching while the PC is locked,
   a game or fullscreen video is running, or you are presenting.
3. If an aquarium is open and the PC gets locked (`QUNS_NOT_PRESENT`), it closes the panes so nothing renders behind the lock screen.

Ebitengine marks fullscreen windows as "display required", which would keep the monitors on forever. Each pane clears that
flag once a second, so the monitors still turn off on your normal power-plan timer.

## Tray menu (the only controls)

Left-click the icon to open the aquarium. Right-click for the menu:

```
Open aquarium
New tank                         new seed; restarts the panes if they are open
───────────────
Tank             ▸ Random · Freshwater · Amazon blackwater · Reef · Kelp forest · Shipwreck ·
                   Under the ice · Twilight zone · Deep sea
Fish             ▸ Few · Some · Lots
Plants & coral   ▸ Sparse · Normal · Dense
Bubbles          ▸ Off · Some · Lots
Speed            ▸ Slow · Normal · Fast
Start when idle  ▸ Off · 1 · 2 · 5 · 10 · 15 · 30 min
Screens          ▸ All screens · Main screen only
Keep this tank                   reuse the last seed instead of a new one each launch
───────────────
Start with Windows               HKCU\...\Run key
Check for updates (v0.1.0)
Quit
```

| Setting | Values | Default |
| --- | --- | --- |
| Fish | Few 4–6 · Some 8–12 · Lots 16–24 (per screen) | Some |
| Plants & coral | Sparse · Normal · Dense (multiplies plant count 0.5× / 1× / 1.6×) | Normal |
| Bubbles | Off · Some · Lots | Some |
| Speed | Slow 0.6× · Normal 1× · Fast 1.5× (swimming, sway and bubbles) | Normal |
| Start when idle | Off, or minutes | 5 min |
| Start with Windows | on / off | on |

Settings are stored in `%APPDATA%\Bitquarium\settings.json`, next to `bitquarium.log`. Panes read the file when they start,
so a change applies the next time the aquarium opens (or straight away with **New tank**). A named mutex makes sure only one
tray icon runs. Launching `bitquarium.exe` again while it is running opens the aquarium.
The first run turns on **Start with Windows**.

The tray icon is a fish from the fish generator, built at startup and wrapped as a PNG-in-ICO.

## Art direction

The art follows bitsai's rules. bitsai's `internal/palette` and `internal/canvas` are copied into `internal/` (same author, MIT).
They are under `internal/` in bitsai, so Go won't let another module import them.

- **Ramps.** Paint only with ramp slots (outline, deep, shade, base, light, highlight). New aquatic materials are one-liners with
  `palette.Shifted("#hex")`: water blues and teals, sand, coral pinks, fish colors.
- **Shapes.** Use `canvas.Spline` + `canvas.Tube` for leaves, eelgrass ribbons, fins, driftwood and coral branches. Use `Shade` for
  lighting from the top left.
- **Cleanup.** Every sprite ends with `Outline`, `Thin` and `Despeckle`, exactly like bitsai's parts.
- **Grounding.** Everything is planted in the sand at a depth (x along the glass, z from back to front), and rocks never pile
  on rocks. The substrate gives a height map. Moss is the only thing that grows on rock (mossy stones in both themes); every
  other plant, coral and urchin stands on the sand. Clownfish use their anemone as a home point. Nothing floats and nothing clips.
- **Sky and water.** A strip of sky with small drifting clouds sits above a rippling waterline. Sky and water are vertical
  gradients through their ramps with the in-between colors added, cross-hatched band to band with 4×4 Bayer dithering instead
  of smooth blending. This is the main 16-bit cue. Freshwater is tinted teal-green and reef is clear blue.
- **Depth.** Three layers: back, middle, front. The back layer is mixed about 40% toward the water color, the way things fade with
  distance underwater. Fish swim in all three layers, so they pass behind and in front of plants.
- **Animation.** Each swaying plant is drawn at startup in 7 lean poses, every row shifted more the higher it sits. Each frame
  a plant picks its pose from a "current": two slow waves rolling across the tank plus gusts of noise, with the plant's own
  offset, so neighbors move alike but never in step and nothing loops.

### Aquascaping rules (a tank a fishkeeper would recognize)

- Each freshwater screen is one of three styles: **iwagumi** (a main stone and companions all leaning the same way, crypts at
  their feet), **nature** (driftwood with ferns, anubias and moss at its foot, a sword clump at the other third) or **Dutch**
  (no hardscape, a sword centerpiece and crypt terraces).
- The back is two staggered rows. The far row holds the tallest plants and fades strongly toward the water; the near row is
  shorter, clearer and only partly filled, standing in the far row's gaps. The kind and color change every 2–4 plants, a few
  open gaps show the water, and heights follow one outline across the screen: a U, a slope down from behind the focal
  point, or a mound behind it. Each plant's fade is jittered a little so neighbors don't melt together.
- Midground plants are individual specimens in odd groups, spaced a plant-width apart and staggered forward and back.
- Pebbles lie on the open sand: between the midground and the carpet, along the front edge, and drifted against the hardscape.
- The front is a hairgrass carpet with an open sand path running back, pebbles along its edges.
- Each screen has one focal point at about a third of its width, never in the center. The substrate slopes up toward the back.
- Reef tanks have low, wide rock islands at the thirds (rocks side by side and front to back, never piled up), three coral kinds
  in one color each on the sand around and in front of the rock, sea fans, staghorn and caulerpa along the back, sea urchins
  and colonies on the open sand.
- Back rows mix three shapes so neighbors never blur together: upright eelgrass ribbons, fine-leaved stem plants and chunky
  paired-leaf bacopa.

### Deep themes

The **twilight zone** and **deep sea** sit below the surface, so they have no sky, waterline, clouds or bubbles. Light rays
are faint in the twilight zone and gone in the deep. Every sprite fades toward the water by a "murk" that grows with depth
(0.2 twilight, 0.45 deep), and fish in the back layer nearly disappear in the deep. Materials whose names start with
`glow` (photophores, lures, jellyfish rims, sea-pen tips) skip the fade, so living light stays bright. Specks sink as marine
snow, some of them twinkling. Jellyfish swim up in bouts of bell beats, rest and sink, and ride a slow current on each screen; a field of vents (one or two tall chimneys among short
ones, their feet in rubble) puffs smoke.

**Jellyfish** (`art.Jelly`) are a glassy bell (more opaque at its edge, with a shine on the crown and the hollow underneath
showing through), glowing canals and sometimes one glowing gonad cluster inside it (never two, which read as eyes), a
scalloped rim that is a band of `glow` light, three or four twisting frilled oral arms, and five to seven fine tentacles that
lag as the bell squeezes, ripple toward their tips and end in a point of light. A beat is eight frames (four squeezing in
0.45 s, four opening), resting is six; each jelly also has a dithered halo drawn with `BlendLighter`, so it adds light to the
water, brightest as the bell squeezes. **Blobfish** live in both deep casts: pink, soft and tadpole-shaped, with a big nose
sagging past the chin over a downturned mouth (`Face: "blob"`), hovering near home just above the bottom.

### Shallow biotopes

**Amazon blackwater**, **kelp forest**, **shipwreck** and **under the ice** keep the sky (or a roof of ice) and bubbles,
and each has its own cast. Blackwater has a slight murk (0.22); trunks of the drowned forest stand up out of it, and items
that rise out of the water (`Emerges`) show through the waterline band: dry above the crest, tinted below it, with the
bright crest running across them, so the water cuts them off and they carry on above it. Kelp sways from the back of the sand nearly to the surface. The wreck is a planked hull settled bow-up, its stern
collapsed to jagged plank ends over the ribs, with corals placed on its deck's attach points. The ice roof is part of the
background, shaped by world x so it runs across bezels, and has no clouds or waterline, and dimmer rays.

Every tank gets a wash of color over everything below the surface, fish included, so they swim in the water rather than
in front of it: soft in freshwater, the wreck and kelp, turquoise going violet toward the sand in the reef, and heavier in
murky and dark water (blackwater, twilight, deep) and under the ice.

Everything planted on the sand gets a little drift of the bed's own sand heaped around its foot, uneven like the swell,
taller the wider the stretch it stands on, as its own item just in front in the bed's shades and fog.

The **treasure chest** is a little 3D box turned 30–45 degrees, seen a little from above like the bed, tipped and sunk, with sand drifted unevenly along its foot; it is drawn closed and open, cropped to one box so both frames share a root.
It has settled crooked, one end sunk, with sand drifted up against it in the substrate's own material, moss, green brass
and barnacles. Like
the crab, where it lies comes from the seed alone, so only one screen has it. Its lid lifts for four seconds in every
twenty, letting out a gush of bubbles (if bubbles are on) and a few coins that tumble onto the sand and fade.

## Reference species

Each row says what the real animal or plant looks like and how the generator draws it.
Fish are built from a body profile plus fins, tail, eye and a pattern, all attached at anchors.
The body is darker on top and lighter underneath (countershading), like real fish.

### Freshwater fish

| Species | Zone | Shape and marks | Behavior |
| --- | --- | --- | --- |
| Neon / cardinal tetra | middle | slender, ~8 px; electric-blue side stripe; red lower rear (cardinal: red belly all the way) | schools of 5–8 |
| Harlequin rasbora | middle | deeper body; copper with a black wedge at the rear | schools |
| Zebra danio | top | slender, gold with blue lengthwise stripes | fast; schools |
| Rummy-nose tetra | middle | silver with a red head | schools |
| Cherry barb, platy, dalmatian molly | everywhere | small, chunky livebearers and barbs in red, orange, yellow, blue or spotted white | potter about on their own |
| Pearl gourami, German blue ram | middle, low | gourami with feelers and pearl spots; small yellow cichlid with blue speckles | the ram keeps a home spot |
| Kuhli loach, bristlenose pleco | bottom | eel-like orange with black bands; flat dark pleco with pale spots | forage along the sand |
| Guppy | top–middle | small body, big fan or veil tail in bright mixed colors | loose groups |
| Betta | top–middle | stocky body with huge flowing fins; one jewel color | one per tank, slow hovering |
| Angelfish | middle | tall triangle; long dorsal, anal and thread-like pelvic fins; silver with 3–4 black bars | slow gliding, often in pairs |
| Dwarf gourami | top–middle | oval; thread-like feelers; orange-red with blue slanted bars | slow and curious |
| Hatchetfish | top | flat back, deep keel-shaped belly; silver | stays just under the surface |
| Corydoras | bottom | arched back, flat belly, barbels; bronze or speckled | groups pick along the sand and sometimes dart up for air |
| Otocinclus | on leaves and glass | small; dark side stripe | clings to leaves and slides along |

Rare and big (2–3× the size of the others; about one tank in three gets one):

| Species | Zone | Shape and marks |
| --- | --- | --- |
| Discus | middle | tall round disc with wavy lines, in blue, red, coral or yellow |
| Oscar | middle–low | big olive cichlid with orange marbling |
| Clown loach | bottom | orange with three thick black bands |
| Silver arowana | just under the surface | long, flat-backed and silver, fins set far back |
| Common pleco | bottom | big brown catfish with ochre spots and a tall dorsal |

### Reef fish

| Species | Zone | Shape and marks | Behavior |
| --- | --- | --- | --- |
| Ocellaris clownfish | at the anemone | oval; orange with 3 white bands edged in black | stays near its anemone |
| Blue tang | open water | flat oval; royal blue, black pattern, yellow tail | long cruises across screens |
| Yellow tang | open water | disc with a pointed snout; all yellow, white spine near the tail | grazes on rocks |
| Royal gramma | near rocks | small; purple front fading to yellow back | hovers at cave mouths |
| Green chromis | middle | small, forked tail; blue-green | schools |
| Firefish goby | low | slender with a tall front fin; white front fading to red-orange tail | hovers over its burrow and darts in |
| Mandarin dragonet | bottom | small and round; swirls of blue and orange | slow hops over rock |
| Powder blue tang | open water | light blue with a black face and white tail | cruises |
| Six-line wrasse, flame angelfish | near rocks | blue-violet with orange stripes; red-orange with black bands | keep near home |
| Banggai cardinal | middle | silver with black bars, tall fins | hangs in the water |
| Yellow watchman goby, bicolor blenny | bottom, low | yellow with blue spots; purple-blue front, orange rear | sit near home |

Rare and big: emperor angelfish (blue with yellow stripes), Moorish idol (white, two black bands, yellow tail end, tall dorsal),
lionfish (white with dark red bands) and porcupine puffer (round, spotted).

### Freshwater plants and hardscape

| Plant | Layer | How it is drawn |
| --- | --- | --- |
| Vallisneria (eelgrass) | back | long ribbon leaves (`Tube`); the strongest sway |
| Cabomba / red stem plants | back | upright stems with a pair of fine, fan-shaped leaves at each node; green or red |
| Amazon sword | middle (centerpiece) | rosette of broad, pointed leaves on stalks |
| Cryptocoryne | middle–front | low rosette of wavy, bronze-green leaves |
| Java fern | at the foot of the wood | blade-shaped leaves with wavy edges from a rhizome |
| Anubias | at the foot of the wood | dark, glossy oval leaves on short stalks; barely sways |
| Java moss | at the foot of the wood | fuzzy dark mounds |
| Dwarf hairgrass | front carpet | dense tufts of thin blades |
| Marimo moss ball | front | round fuzzy ball on the sand |
| Stones | — | grey-blue angular stones; one main stone at a third of the screen |
| Driftwood | — | branching wood that reuses bitsai's trunk-and-branch ideas with the `deadwood` and bark ramps |

### Reef corals

| Coral | How it is drawn |
| --- | --- |
| Live rock | faceted rocks with purple coralline patches, set side by side in low islands |
| Staghorn (Acropora) | branching tree of `Tube` strokes with lighter growing tips |
| Brain coral | dome with a winding groove pattern |
| Mushroom coral | flat discs on rock |
| Zoanthids | clusters of tiny, brightly colored polyps |
| Toadstool leather coral | stalk with a mushroom cap; sways gently |
| Sea fan | flat fan of fine branches in purple or red; sways |
| Bubble-tip anemone | column with many swaying, bulb-tipped tentacles; home for the clownfish |
| Grape caulerpa | green fronds made of little grape-like beads |

### Effects

- **Bubbles.** An air-stone column in some tanks, tiny oxygen bubbles rising off plant leaves (pearling), and the odd bubble from a fish.
  Bubbles wobble as they rise, speed up, and pop in two frames at the surface.
- **Light rays.** 3–6 slanted, dithered beams from the surface that slowly drift and pulse.
- **Sky and waterline.** 2–4 small pixel clouds drift across the sky strip. The waterline is a bright crest with sky above
  and water below, redrawn every frame from three slow waves of different lengths plus a rare swell of one or two pixels.
- **The crab.** About one tank in four has a blocky orange crab that scuttles sideways along the front of the sand, stops
  for a while and sets off again.
- **Particles.** Slowly drifting specks, which make the water look deep for almost no cost.
- **Caustics** (the moving light pattern on the sand) come later, in milestone 7.

## Fish behavior

Each fish has a few simple states. There is no physics engine.

- **Cruise.** Steer toward a wander target inside the species' depth band.
- **Hover.** Slow down and flutter the fins.
- **Dart.** A short burst of speed.
- **School.** Only schooling species (tetras, rasboras, danios, hatchetfish, chromis) school, and a real school turns up in
  only about 40% of tanks; the rest of the stock is a few each of many species. School members hold loose spots behind a
  leader, and now and then one wanders off on its own for a while before rejoining. Everyone else keeps to themselves,
  even fish of the same species.
- **Forage** (bottom fish). Skitter along the sand and pause.
- **Graze** (otocinclus). Slide slowly along the front glass.
- **Home** (clownfish, gramma, goby, blenny, wrasse, ram). Stay within a radius of the anemone or their own spot.

A fish turns around with 1–2 squashed turn frames instead of flipping instantly. The tail wags over 4 frames, and a soft wave rolls back along the dorsal and anal fins with it, still at the front and growing toward the trailing tips (about thirteen pixels change a frame on an average fish), so they look alive without drawing the eye.
The glass at the far left and far right of the whole tank is the only wall. Bezels between monitors are not walls.
The **Speed** setting scales movement, sway and bubbles.

## Project layout

```text
cmd/bitquarium/        the tray exe
cmd/bitquarium-scene/  the pane exe
cmd/mkicon/            writes the .ico the release embeds in both exes
internal/
  palette/ canvas/   copied from bitsai, plus aquatic materials
  win/               Win32 calls x/sys/windows lacks: idle time, monitors, Esc hotkey, job object, autostart
  tank/              seed → tank: theme, substrate, hardscape, plants, corals, fish list (pure, deterministic)
  art/               sprite generators: fish, plants, corals, rocks, wood, water, bubbles
  sim/               fixed-step behavior for fish, bubbles and particles
  scene/             Ebitengine game for one pane of the world
  tray/              menu, idle watcher, pane launcher (job object), autostart
  icon/              the tray and exe icon: a clownfish from the fish generator
  settings/          settings.json
  update/            GitHub Releases self-update
```

## Milestones

Each milestone ends with something you can run.

| # | Milestone | Done when |
| :-: | --- | --- |
| ✅ 1 | **Tray + empty panes.** Menu wired to settings, single instance, autostart, idle watcher, one pane per monitor showing the dithered water and a test square that crosses all screens. `Esc` closes everything. | Task Manager shows ~0% CPU and < 15 MB for the tray over 10 min. The square crosses monitors without a jump. `Esc` leaves no pane processes. The display still sleeps on its normal timer. |
| ✅ 2 | **Static freshwater tank.** Copy palette/canvas, add materials, substrate, stones, driftwood and all freshwater plants (not moving yet). | `go test` writes a contact sheet of 24 random tanks (`docs/tanks.png`), and the art lint passes. |
| ✅ 3 | **Freshwater fish.** Fish generator for the 10 freshwater types, swim and turn frames, behaviors, schooling, depth layers. | Fish contact sheet (`docs/fish.png`). Determinism test passes. Fish cross screens. |
| ✅ 4 | **Motion and atmosphere.** Plant sway, bubbles, pearling, light rays, surface, particles, depth tint. | Panes stay under the CPU/RAM targets with "Lots" on every setting. |
| ✅ 5 | **Reef.** Live rock, corals, anemone, reef fish. Tank setting Random / Freshwater / Reef. | Reef contact sheets. Art lint covers both themes. |
| ✅ 6 | **Ship it.** Generated `.ico`, `go-winres` manifest and version info, a GitHub Actions release on each `v*` tag, **Check for updates**. | Tagging `v0.1.0` produces a release, and an older build updates itself from the tray. |
| 7 | **Extras, only if you want them.** Caustics, day/night colors that follow the clock, shareable tank codes (like bitsai's share codes). | — |

## Testing

These follow bitsai's approach:

- **Golden renders.** Each generator has fixed-seed PNG goldens, so art changes show up as diffs.
- **Art lint over 1,000 random tanks.** No clipped sprites. Every plant and coral is rooted on the substrate or an attach point.
  No fish spawns inside rock. Fish base colors contrast with the water behind them. Every screen has a focal point.
- **Determinism.** Build two worlds from the same seed, step both 10,000 ticks, and check the state hashes match.
  This is the test that keeps multi-monitor sync honest.
- **Contact sheets** are rebuilt with environment variables, the same way bitsai's are (`BITQUARIUM_SHEET=... go test ./internal/tank -run Sheet`).

## Updates

**Check for updates** reads `api.github.com/repos/HighSkai/bitquarium/releases/latest`. The first click only checks; if a newer
release exists the menu item becomes **Install vX.Y.Z**, and a second click installs it:

1. Downloads `bitquarium.exe`, `bitquarium-scene.exe` and `checksums.txt`, and checks each exe's SHA-256. A bad or
   incomplete download leaves the installed version untouched.
2. Closes any open panes, moves the old exes aside to `.old` (Windows allows renaming a running exe), and puts the new ones in place.
3. Starts the new tray with `--after-update`, which waits for the old one to exit, then deletes the `.old` files.

A dev build is never offered an update. The release workflow (`.github/workflows/release.yml`) runs on each `v*` tag: tests,
the icon and version resources (go-winres), `-X internal/update.Version=<tag>`, checksums, and the GitHub release.

## Left out on purpose

- A settings window. The tray menu is the only UI, as you asked.
- Sound and macOS/Linux support. The idle check, fullscreen check and job object are Windows-only.
- Automatic update checks. Updates are only checked when you click the menu item.
- Code signing. Without it, Windows SmartScreen warns the first time a downloaded exe runs. Signing costs money every year.

## Milestone 1 findings

1. **Tray RAM.** With Ebitengine in the same exe the tray used 56 MB, so it was split into two exes (see above).
2. **Display sleep.** Ebitengine keeps the display awake when fullscreen, so panes clear that flag.
   Not yet confirmed with `powercfg /requests`, which needs an admin terminal.
3. **Focus.** A pane started in the background opened behind other windows. Panes are now always-on-top, and `Esc` is a
   global hotkey owned by the tray. Panes also open unfocused.
4. **Mixed-DPI monitors.** Only tested on one 2880×1800 screen. The layout math is unit-tested for side-by-side 1080p,
   1440p and 4K screens, but the real check needs a second monitor.
5. Windows 11 puts new tray icons in the `^` overflow. That is where you want it; drag it onto the taskbar to pin it.
6. **Frozen on opening, and a crash.** On an AMD Radeon 780M laptop a tank now and then froze as it opened, and once the
   PC blue-screened (0x133) inside Windows' vsync hardware-flip-queue handling, right after a test pane closed. Panes now
   ask for a transparent screen, so Windows composes them like any window (and Ebitengine uses OpenGL) instead of
   flipping a full-screen DirectX swap chain to the display. As a safety net, a pane whose loop or drawing stalls in its
   first 30 s exits and the tray reopens the same tank, and each pane logs how its first 10 s went.

## Sources

- Your bitsai repo: [github.com/HighSkai/bitsai](https://github.com/HighSkai/bitsai): palette, canvas, anchor and lint approach.
- Freshwater plants: [Aquarium Co-Op: easy plants](https://www.aquariumcoop.com/blogs/aquarium/easy-aquarium-plants),
  [Chewy: live aquarium plants](https://www.chewy.com/education/fish/general/live-aquarium-plants),
  [list of freshwater aquarium plant species](https://wiki.riteme.site/wiki/Freshwater_aquarium_plant_species).
- Reef: [Bulk Reef Supply: beginner corals](https://www.bulkreefsupply.com/content/post/top-beginner-corals-for-saltwater-reef-tanks),
  [LiveAquaria: popular saltwater fish](https://www.liveaquaria.com/blogs/stocking-your-aquarium/popular-saltwater-fish-for-beginners).
- Pixel fish, for size and motion reference only (the art is generated, never copied):
  [angelfish pixel animation](https://operating-potato.github.io/Aquarium/Pterophyllum_scalare),
  [Pixel FancyFish guppies, 16×13 px](https://chancekite.itch.io/pixelfancyfish-guppyfish),
  [Pixel Gnome fish pack](https://pixelgnome.itch.io/fish).
- Procedural plants: [pixel plant L-system generator](https://xkatiesix.itch.io/pixelplant),
  [L-systems lecture notes (from *The Algorithmic Beauty of Plants*)](https://www.cs.umd.edu/class/fall2018/cmsc425/Lects/lect13-L-systems.pdf).
- Libraries: [Ebitengine](https://ebitengine.org), [fyne.io/systray](https://pkg.go.dev/fyne.io/systray),
  Win32 [`GetLastInputInfo`](https://learn.microsoft.com/windows/win32/api/winuser/nf-winuser-getlastinputinfo),
  [`SHQueryUserNotificationState`](https://learn.microsoft.com/windows/win32/api/shellapi/nf-shellapi-shqueryusernotificationstate).
