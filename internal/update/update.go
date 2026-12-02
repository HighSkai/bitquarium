// Package update checks GitHub Releases for a newer Bitquarium and installs it
// next to the running one.
package update

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Version is this build's release tag; the release workflow sets it with -ldflags.
var Version = "dev"

// API is the latest-release endpoint; tests point it at a local server.
var API = "https://api.github.com/repos/HighSkai/bitquarium/releases/latest"

// Files are what a release ships, and what Apply replaces.
var Files = []string{"bitquarium.exe", "bitquarium-scene.exe"}

const maxDownload = 64 << 20 // no Bitquarium exe is anywhere near this

type Release struct {
	Tag    string `json:"tag_name"`
	Assets []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

var client = &http.Client{Timeout: 2 * time.Minute}

// Latest asks GitHub for the newest release.
func Latest(ctx context.Context) (Release, error) {
	var rel Release
	body, err := get(ctx, API)
	if err != nil {
		return rel, err
	}
	defer body.Close()
	err = json.NewDecoder(body).Decode(&rel)
	return rel, err
}

// Newer reports whether tag is a later version than current. A dev build is
// never offered an update, so it can't be replaced by accident.
func Newer(tag, current string) bool {
	a, okA := parse(tag)
	b, okB := parse(current)
	if !okA || !okB {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}

func parse(v string) ([3]int, bool) {
	var n [3]int
	_, err := fmt.Sscanf(strings.TrimPrefix(v, "v"), "%d.%d.%d", &n[0], &n[1], &n[2])
	return n, err == nil
}

// Apply downloads the release's files into dir, checks each against the
// release's checksums.txt, and only then swaps them in. The running tray exe
// can't be overwritten but can be renamed, so it moves aside to .old for
// Cleanup to delete on the next start.
//
// The checksums catch broken or truncated downloads. They come from the same
// release, so they don't protect against a compromised GitHub account; code
// signing would, and is out of scope (see PLAN.md).
func Apply(ctx context.Context, rel Release, dir string) error {
	urls := map[string]string{}
	for _, a := range rel.Assets {
		urls[a.Name] = a.URL
	}
	sums, err := checksums(ctx, urls["checksums.txt"])
	if err != nil {
		return err
	}
	for _, name := range Files {
		if err := download(ctx, urls[name], filepath.Join(dir, name+".new"), sums[name]); err != nil {
			removeNew(dir)
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	for _, name := range Files {
		path := filepath.Join(dir, name)
		os.Remove(path + ".old")
		if err := os.Rename(path, path+".old"); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := os.Rename(path+".new", path); err != nil {
			os.Rename(path+".old", path) // put the old one back rather than leave nothing
			return err
		}
	}
	return nil
}

// Cleanup deletes what the last update moved aside. It fails quietly while
// the old tray is still exiting; the next start gets it.
func Cleanup(dir string) {
	for _, name := range Files {
		os.Remove(filepath.Join(dir, name+".old"))
	}
}

func removeNew(dir string) {
	for _, name := range Files {
		os.Remove(filepath.Join(dir, name+".new"))
	}
}

func checksums(ctx context.Context, url string) (map[string]string, error) {
	if url == "" {
		return nil, errors.New("the release has no checksums.txt")
	}
	body, err := get(ctx, url)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	sums := map[string]string{}
	sc := bufio.NewScanner(io.LimitReader(body, 1<<16))
	for sc.Scan() { // "<sha256>  <name>" per line, as sha256sum writes it
		if f := strings.Fields(sc.Text()); len(f) == 2 {
			sums[strings.TrimPrefix(f[1], "*")] = strings.ToLower(f[0])
		}
	}
	return sums, sc.Err()
}

func download(ctx context.Context, url, path, want string) error {
	if url == "" || want == "" {
		return errors.New("missing from the release")
	}
	body, err := get(ctx, url)
	if err != nil {
		return err
	}
	defer body.Close()
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(body, maxDownload+1))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	switch {
	case err != nil:
	case n > maxDownload:
		err = errors.New("download is too large")
	case hex.EncodeToString(h.Sum(nil)) != want:
		err = errors.New("checksum doesn't match")
	}
	if err != nil {
		os.Remove(path)
	}
	return err
}

func get(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "bitquarium-updater")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return resp.Body, nil
}
