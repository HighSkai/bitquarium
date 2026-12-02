package tray

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows must accept the icon the way systray loads it, or the tray shows a blank slot.
func TestIconLoadsInWindows(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fish.ico")
	if err := os.WriteFile(path, icon(), 0o644); err != nil {
		t.Fatal(err)
	}
	const imageIcon, lrLoadFromFile, lrDefaultSize = 1, 0x10, 0x40
	p, _ := windows.UTF16PtrFromString(path)
	h, _, err := windows.NewLazySystemDLL("user32.dll").NewProc("LoadImageW").
		Call(0, uintptr(unsafe.Pointer(p)), imageIcon, 0, 0, lrLoadFromFile|lrDefaultSize)
	if h == 0 {
		t.Fatalf("LoadImageW rejected the icon: %v", err)
	}
	if out := os.Getenv("BITQUARIUM_ICON"); out != "" { // write a big copy to look at
		f, _ := os.Create(out)
		png.Encode(f, scale(fishIcon(), 16))
		f.Close()
	}
}

func TestFishIconFitsWithoutClipping(t *testing.T) {
	img := fishIcon()
	for x := range 16 {
		if img.RGBAAt(x, 0).A != 0 || img.RGBAAt(x, 15).A != 0 {
			t.Fatalf("fish touches the top or bottom edge at x=%d", x)
		}
	}
}
