package icon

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
	if err := os.WriteFile(path, ICO(1, 2, 3, 16), 0o644); err != nil {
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
		png.Encode(f, Scale(Fish(), 16))
		f.Close()
	}
}

func TestFishFillsTheIcon(t *testing.T) {
	img, seen := Fish(), 0 // Fish panics if the fish doesn't fit
	for y := range 16 {
		for x := range 16 {
			if img.RGBAAt(x, y).A != 0 {
				seen++
			}
		}
	}
	if seen < 40 {
		t.Fatalf("only %d pixels drawn; the fish is too small to read", seen)
	}
}
