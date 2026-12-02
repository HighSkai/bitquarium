# bitquarium

**A 16-bit pixel-art aquarium that lives in your Windows tray.**

When your PC goes idle, or you click the tray icon, every monitor becomes one long fish tank: sand, rocks, swaying plants
or corals, bubbles, and fish that swim from one screen to the next. Press `Esc` and it goes back to the tray.
In the tray it uses no CPU and no GPU.

Everything is generated from a seed in the same style as [bitsai](https://github.com/HighSkai/bitsai). There are no image files.

**Status:** milestone 1 of 7. The tray, idle start and fullscreen panes work; the tank is still empty water with a test square.
See [PLAN.md](PLAN.md) for the design and milestones.

## Build and run

Needs Go 1.26+ on Windows. Both exes must be in the same folder.

```powershell
go build -ldflags "-H=windowsgui" -o . ./cmd/...
.\bitquarium.exe
```

Left-click the fish in the tray (under the `^` by the clock) to open the aquarium. Press `Esc` to close it.
Right-click the fish for settings. Settings and a log are kept in `%APPDATA%\Bitquarium`.

```powershell
go test ./...
```

## License

[MIT](LICENSE)
