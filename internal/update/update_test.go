package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		tag, cur string
		want     bool
	}{
		{"v0.2.0", "v0.1.9", true},
		{"v1.0.0", "v0.9.9", true},
		{"v0.1.10", "v0.1.9", true},
		{"v0.1.0", "v0.1.0", false},
		{"v0.1.0", "v0.2.0", false},
		{"v9.9.9", "dev", false}, // dev builds are never replaced
		{"nightly", "v0.1.0", false},
	} {
		if got := Newer(c.tag, c.cur); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.tag, c.cur, got, c.want)
		}
	}
}

// release serves a fake GitHub release whose files have the given contents;
// corrupt names a file whose served bytes won't match its checksum.
func release(t *testing.T, files map[string]string, corrupt string) Release {
	sums := ""
	for name, body := range files {
		h := sha256.Sum256([]byte(body))
		sums += fmt.Sprintf("%s  %s\n", hex.EncodeToString(h[:]), name)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/checksums.txt", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, sums) })
	for name, body := range files {
		if name == corrupt {
			body += "!"
		}
		mux.HandleFunc("/"+name, func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, body) })
	}
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	var rel Release
	raw := fmt.Sprintf(`{"tag_name":"v9.0.0","assets":[{"name":"checksums.txt","browser_download_url":%q}`, srv.URL+"/checksums.txt")
	for name := range files {
		raw += fmt.Sprintf(`,{"name":%q,"browser_download_url":%q}`, name, srv.URL+"/"+name)
	}
	if err := json.Unmarshal([]byte(raw+"]}"), &rel); err != nil {
		t.Fatal(err)
	}
	return rel
}

func install(t *testing.T) string {
	dir := t.TempDir()
	for _, name := range Files {
		os.WriteFile(filepath.Join(dir, name), []byte("old "+name), 0o644)
	}
	return dir
}

func read(t *testing.T, path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestApplyReplacesBothExes(t *testing.T) {
	dir := install(t)
	rel := release(t, map[string]string{"bitquarium.exe": "new tray", "bitquarium-scene.exe": "new scene"}, "")
	if err := Apply(context.Background(), rel, dir); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(dir, "bitquarium.exe")) != "new tray" || read(t, filepath.Join(dir, "bitquarium-scene.exe")) != "new scene" {
		t.Fatal("the exes weren't replaced")
	}
	if read(t, filepath.Join(dir, "bitquarium.exe.old")) != "old bitquarium.exe" {
		t.Fatal("the old tray wasn't kept aside")
	}
	Cleanup(dir)
	if _, err := os.Stat(filepath.Join(dir, "bitquarium.exe.old")); !os.IsNotExist(err) {
		t.Fatal("Cleanup left the old exe behind")
	}
}

// A bad download must leave the installed exes exactly as they were.
func TestApplyKeepsTheOldVersionOnABadDownload(t *testing.T) {
	dir := install(t)
	rel := release(t, map[string]string{"bitquarium.exe": "new tray", "bitquarium-scene.exe": "new scene"}, "bitquarium-scene.exe")
	if err := Apply(context.Background(), rel, dir); err == nil {
		t.Fatal("a corrupt download was accepted")
	}
	for _, name := range Files {
		if got := read(t, filepath.Join(dir, name)); got != "old "+name {
			t.Errorf("%s is now %q, want the old one kept", name, got)
		}
		if _, err := os.Stat(filepath.Join(dir, name+".new")); !os.IsNotExist(err) {
			t.Errorf("%s.new was left behind", name)
		}
	}
}

func TestApplyNeedsChecksums(t *testing.T) {
	dir := install(t)
	rel := release(t, map[string]string{"bitquarium.exe": "new tray"}, "") // scene exe missing from the release
	if err := Apply(context.Background(), rel, dir); err == nil {
		t.Fatal("an incomplete release was installed")
	}
	if read(t, filepath.Join(dir, "bitquarium.exe")) != "old bitquarium.exe" {
		t.Fatal("the tray was replaced from an incomplete release")
	}
}
