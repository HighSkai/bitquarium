# bitquarium

**A 16-bit pixel-art aquarium that lives in your Windows tray.**

When your PC goes idle, or you click the tray icon, every monitor becomes one long fish tank: sand, rocks, swaying plants
or corals, bubbles, and fish that swim from one screen to the next. Click to drop a pinch of food and watch them dash
for it. Press `Esc` and it goes back to the tray.
In the tray it uses no CPU and no GPU.

Everything is generated from a seed in the same style as [bitsai](https://github.com/HighSkai/bitsai). There are no image files.
Each tank's water has its own faint color, heavier where it's murky, dark or under ice, and everything on the bottom sits
settled into the sand, as if it had been there a while.

<img src="docs/freshwater.png" alt="A planted freshwater tank under a sky with clouds: an angelfish, gouramis and red tetras over sword plants, vallisneria and stem plants, a branch of driftwood, a hairgrass carpet, and a mossy treasure chest half sunk in the soil with a little crab beside it" width="100%">

## Install

Download `bitquarium.exe` and `bitquarium-scene.exe` from the [latest release](https://github.com/HighSkai/bitquarium/releases/latest),
put them in the same folder, and run `bitquarium.exe`. The exes aren't code-signed, so Windows SmartScreen may warn the first time;
choose **More info → Run anyway**.

## Using it

- Bitquarium sits in the tray, under the `^` by the clock. **Left-click** the clownfish to open the aquarium, and press `Esc` to close it.
- **Click** anywhere in the water to drop a pinch of food. The fish dash over to eat it, then go back to swimming as before.
  Move the mouse to see where you're pointing; the pointer hides again when it's still.
- It also opens by itself when the PC has been idle for 5 minutes, but not while you're gaming, watching fullscreen video,
  presenting, or locked. Your monitors still turn off on their normal power-plan timer.
- **Right-click** for everything else: tank type (random or any of the eight below), how many fish, how dense the plants and corals are,
  bubbles, speed, the idle time, which screens, keeping the same tank, starting with Windows, and checking for updates.
- With more than one monitor the tank spans all of them, and fish swim from screen to screen.
- Settings and a log are kept in `%APPDATA%\Bitquarium`.

## Tank types

<table>
<tr>
<td width="50%"><img src="docs/freshwater.png" alt="Freshwater: sword plants, stem plants, driftwood and a hairgrass carpet, with an angelfish, gouramis and tetras"><br><b>Freshwater</b></td>
<td width="50%"><img src="docs/blackwater.png" alt="Amazon blackwater: two drowned trunks rising through the waterline into the air, sword plants and sunken branches in tea-brown water, with discus, an angelfish and pencilfish"><br><b>Amazon blackwater</b></td>
</tr>
<tr>
<td><img src="docs/reef.png" alt="Reef: corals, sea fans, toadstool leathers and live rock on white sand, with tangs, chromis, clownfish and a treasure chest"><br><b>Reef</b></td>
<td><img src="docs/kelp.png" alt="Kelp forest: giant kelp from the sand to the surface over boulders, with garibaldi, señoritas, a giant sea bass and a treasure chest"><br><b>Kelp forest</b></td>
</tr>
<tr>
<td><img src="docs/wreck.png" alt="Shipwreck: a broken-backed hull with a torn sail and coral on its deck, an anchor and barrels, sweepers and a big grouper, and a treasure chest with its lid open in a gush of bubbles"><br><b>Shipwreck</b></td>
<td><img src="docs/ice.png" alt="Under the ice: pale light through a roof of ice hung with icicles, grey silt, sponges, white anemones and short kelp, with icefish and a treasure chest"><br><b>Under the ice</b></td>
</tr>
<tr>
<td><img src="docs/twilight.png" alt="Twilight zone: dim blue water over basalt, black coral, sea pens and glass sponges, with lanternfish, a crab, two pink blobfish hovering in front of the rocks and glowing jellyfish"><br><b>Twilight zone</b></td>
<td><img src="docs/deep.png" alt="Deep sea: near-black water, hydrothermal vents with tube worms at their feet, glowing sea pens, a blobfish on the bottom and three jellyfish glowing cyan, violet and pink"><br><b>Deep sea</b></td>
</tr>
</table>

- **Freshwater:** a planted aquascape under the sky: stones or driftwood, a back of grasses and stem plants, a hairgrass carpet.
- **Amazon blackwater:** a flooded forest in murky tea-brown water. Trunks of the drowned forest rise up through the
  waterline into the air, roots trailing from their branches, with sunken branches, drifts of fallen leaves, a few swords,
  and tetras, pencilfish, apistos and wild discus.
- **Reef:** live-rock islands, corals and sea fans on white sand in water with a faint turquoise-to-violet glow, clownfish at their anemone.
- **Kelp forest:** cold green water and giant kelp swaying from the sand right up to the surface, boulders, sea stars,
  purple urchins and red algae, with garibaldi, señoritas, sheephead and now and then a giant sea bass.
- **Shipwreck:** a planked, copper-bottomed hull across the middle of the tank, holed and barnacled, its stern broken open to
  the ribs and its snapped mast trailing a torn sail, coral taking hold on its deck, barrels and an anchor in the sand, with sweepers and sergeant majors schooling round it, a moray in the rubble and maybe a goliath grouper.
- **Under the ice:** pale, faintly milky light through a roof of sea ice hung with icicles, grey silt, sponges, white anemones and short
  kelp, with icefish, arctic char, polar cod and the odd Greenland shark.
- **Twilight zone:** a few hundred meters down. No sky, dim blue water, basalt and grey silt, black coral, sea pens and glass
  sponges, lanternfish and hatchetfish dotted with glowing photophores, a blobfish sagging just above the silt, and jellyfish
  pulsing by in a glow of their own light.
- **Deep sea:** where no sunlight reaches. Near-black water you can't see far through, a range of hydrothermal vents puffing smoke
  with tube worms at their feet, glowing sea pens, anglerfish, viperfish and dragonfish carrying their own lights, a glum
  blobfish hovering over the bottom, and marine snow falling through it all. Jellyfish drift through both deep tanks:
  see-through bells with glowing canals and a rim of lights, frilled arms and long tentacles tipped with light, a soft
  halo around them that flares each time the bell squeezes.

## The cast

Eighty species across the eight tanks, each with its own body shape, fins, pattern and behavior. Most fish keep
to themselves; a school of tetras, danios or chromis turns up in some tanks. Corydoras forage on the sand and dash up for
air, otos graze the glass, and clownfish stay by their anemone. About one tank in three also gets a rare big fish: a discus,
oscar, clown loach, silver arowana or pleco; a black ghost knifefish in blackwater; an emperor angelfish, Moorish idol,
lionfish or porcupine puffer on a reef; a giant sea bass in the kelp, a goliath grouper at the wreck, a Greenland shark or
wolffish under the ice, an oarfish in the twilight zone or a gulper eel in the deep. And about one in four has a little
orange crab scuttling along the sand. Rarer still, a mossy old treasure chest lies tipped and half sunk in the sand
somewhere, sand drifted up around it: about one tank in five (one wreck in two), never in the dark. Every so often its lid
lifts in a gush of bubbles and tosses a few coins onto the sand.

<details>
<summary>Every species, in three looks, facing both ways and turning</summary>

<img src="docs/fish.png" alt="Every species in three looks, facing both ways and turning" width="60%">

</details>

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
