# bitquarium

**A 16-bit pixel-art aquarium that lives in your Windows tray.**

When your PC goes idle, or you click the tray icon, every monitor becomes one long fish tank: sand, rocks, swaying plants
or corals, bubbles, and fish that swim from one screen to the next. Press `Esc` and it goes back to the tray.
In the tray it uses no CPU and no GPU.

Everything is generated from a seed in the same style as [bitsai](https://github.com/HighSkai/bitsai). There are no image files.

<img src="docs/freshwater.png" alt="A freshwater iwagumi tank under a sky with clouds: a rare discus, a betta, platies and tetras over seiryu stones, crypts, red-topped rotala, vallisneria and a hairgrass carpet with a sand path" width="100%">

<img src="docs/reef.png" alt="A reef tank under a sky with clouds: a powder blue tang, a yellow tang and a clownfish pair at their anemone over low live-rock islands with staghorn, sea fans and zoanthids" width="100%">

<img src="docs/deep.png" alt="A deep-sea tank in near darkness: a hydrothermal vent puffing smoke with red-tipped tube worms at its foot, glowing jellyfish and sea pens, viperfish and rattails" width="100%">

## Install

Download `bitquarium.exe` and `bitquarium-scene.exe` from the [latest release](https://github.com/HighSkai/bitquarium/releases/latest),
put them in the same folder, and run `bitquarium.exe`. The exes aren't code-signed, so Windows SmartScreen may warn the first time;
choose **More info → Run anyway**.

## Using it

- Bitquarium sits in the tray, under the `^` by the clock. **Left-click** the clownfish to open the aquarium, and press `Esc` to close it.
- It also opens by itself when the PC has been idle for 5 minutes, but not while you're gaming, watching fullscreen video,
  presenting, or locked. Your monitors still turn off on their normal power-plan timer.
- **Right-click** for everything else: tank type (random or any of the eight below), how many fish, how dense the plants and corals are,
  bubbles, speed, the idle time, which screens, keeping the same tank, starting with Windows, and checking for updates.
- With more than one monitor the tank spans all of them, and fish swim from screen to screen.
- Settings and a log are kept in `%APPDATA%\Bitquarium`.

## Tank types

- **Freshwater:** a planted aquascape under the sky: stones or driftwood, a back of grasses and stem plants, a hairgrass carpet.
- **Amazon blackwater:** a flooded forest in murky tea-brown water. Trunks of the drowned forest standing up out of the
  water with roots trailing from their branches, sunken branches, drifts of fallen leaves, a few swords, and tetras,
  pencilfish, apistos and wild discus.
- **Reef:** live-rock islands, corals and sea fans on white sand, clownfish at their anemone.
- **Kelp forest:** cold green water and giant kelp swaying from the sand right up to the surface, boulders, sea stars,
  purple urchins and red algae, with garibaldi, señoritas, sheephead and now and then a giant sea bass.
- **Shipwreck:** a planked, copper-bottomed hull across the middle of the tank, holed and barnacled, its stern broken open to
  the ribs and its snapped mast trailing a torn sail, coral taking hold on its deck, barrels and an anchor in the sand, with sweepers and sergeant majors schooling round it, a moray in the rubble and maybe a goliath grouper.
- **Under the ice:** pale, faintly milky light through a roof of sea ice hung with icicles, grey silt, sponges, white anemones and short
  kelp, with icefish, arctic char, polar cod and the odd Greenland shark.
- **Twilight zone:** a few hundred meters down. No sky, dim blue water, basalt and grey silt, black coral, sea pens and glass
  sponges, lanternfish and hatchetfish dotted with glowing photophores, jellyfish drifting by.
- **Deep sea:** where no sunlight reaches. Near-black water you can't see far through, a range of hydrothermal vents puffing smoke
  with tube worms at their feet, glowing sea pens and jellies, anglerfish, viperfish and dragonfish carrying their own lights,
  and marine snow falling through it all.

## The cast

Nineteen freshwater and thirteen reef species, each with its own body shape, fins, pattern and behavior. Most fish keep
to themselves; a school of tetras, danios or chromis turns up in some tanks. Corydoras forage on the sand and dash up for
air, otos graze the glass, and clownfish stay by their anemone. About one tank in three also gets a rare big fish: a discus,
oscar, clown loach, silver arowana or pleco, or on a reef an emperor angelfish, Moorish idol, lionfish or porcupine puffer. And
about one in four has a little orange crab scuttling along the sand. Rarer still, a mossy old treasure chest lies sunk
crooked in the sand somewhere: about one tank in five (one wreck in two), never in the dark. Every so often its lid lifts in a gush of bubbles
and tosses a few coins onto the sand.

<img src="docs/fish.png" alt="Every species in three looks, facing both ways and turning" width="60%">

## Build

Needs Go 1.26+ on Windows. Both exes must be in the same folder.

```powershell
go build -ldflags "-H=windowsgui" -o . ./cmd/bitquarium ./cmd/bitquarium-scene
.\bitquarium.exe
```

```powershell
go test ./...
```

Tagging `vX.Y.Z` runs [the release workflow](.github/workflows/release.yml), which builds both exes with the icon and version
in them and publishes them with their checksums. See [PLAN.md](PLAN.md) for the design.

## License

[MIT](LICENSE)
