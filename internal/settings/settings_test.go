package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadSaveRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "settings.json")

	s, first, err := Load(path)
	if err != nil || !first || s != Default() {
		t.Fatalf("missing file: got %+v first=%v err=%v, want defaults and first", s, first, err)
	}

	s.Fish, s.IdleMinutes, s.KeepTank, s.Seed = "lots", 0, true, 42
	if err := s.Save(path); err != nil {
		t.Fatal(err)
	}
	got, first, err := Load(path)
	if err != nil || first || got != s {
		t.Fatalf("got %+v first=%v err=%v, want %+v", got, first, err, s)
	}
}

func TestMissingFieldsKeepDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(path, []byte(`{"speed":"fast"}`), 0o644)
	s, _, err := Load(path)
	want := Default()
	want.Speed = "fast"
	if err != nil || s != want {
		t.Fatalf("got %+v err=%v, want %+v", s, err, want)
	}
}

func TestDamagedFileFallsBackToDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(path, []byte(`{"speed":`), 0o644)
	s, _, err := Load(path)
	if err == nil || s != Default() {
		t.Fatalf("got %+v err=%v, want defaults and an error", s, err)
	}
}
