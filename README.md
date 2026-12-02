# bitquarium

**A 16-bit pixel-art aquarium that lives in your Windows tray.**

When your PC goes idle, or you click the tray icon, every monitor becomes one long fish tank: sand, rocks, swaying plants
or corals, bubbles, and fish that swim from one screen to the next. Press `Esc` and it goes back to the tray.
In the tray it uses no CPU and no GPU.

Everything is generated from a seed in the same style as [bitsai](https://github.com/HighSkai/bitsai). There are no image files.

<img src="docs/freshwater.png" alt="A freshwater tank: a harlequin school, a dwarf gourami and neon tetras among sword plants, vallisneria, stem plants and driftwood, with an air-stone bubble column and light rays" width="100%">

<img src="docs/reef.png" alt="A reef tank: a blue tang, a clownfish pair above their anemone, green chromis, a royal gramma and a firefish over live rock with staghorn, sea fans and toadstool corals" width="100%">

## Install

Download `bitquarium.exe` and `bitquarium-scene.exe` from the [latest release](https://github.com/HighSkai/bitquarium/releases/latest),
put them in the same folder, and run `bitquarium.exe`. The exes aren't code-signed, so Windows SmartScreen may warn the first time;
choose **More info → Run anyway**.

## Using it

- Bitquarium sits in the tray, under the `^` by the clock. **Left-click** the clownfish to open the aquarium, and press `Esc` to close it.
- It also opens by itself when the PC has been idle for 5 minutes, but not while you're gaming, watching fullscreen video,
  presenting, or locked. Your monitors still turn off on their normal power-plan timer.
- **Right-click** for everything else: tank type (random, freshwater, reef), how many fish, how dense the plants and corals are,
  bubbles, speed, the idle time, which screens, keeping the same tank, starting with Windows, and checking for updates.
- With more than one monitor the tank spans all of them, and fish swim from screen to screen.
- Settings and a log are kept in `%APPDATA%\Bitquarium`.

## The cast

Ten freshwater and seven reef species, each with its own body shape, fins, pattern and behavior: tetras and chromis school,
corydoras forage on the sand and dash up for air, otos graze the glass, and clownfish stay by their anemone.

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
