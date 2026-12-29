package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ribotic/plugin-sdk/manifest"
)

// TestRelease makes a key and a release, checks it, and then spoils it.
func TestRelease(t *testing.T) {
	tmp := t.TempDir()
	dist, key, plugin := filepath.Join(tmp, "dist"), filepath.Join(tmp, "dev.key"), filepath.Join(tmp, "plugin.json")
	write := func(name, text string) {
		t.Helper()
		if err := os.WriteFile(name, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	do := func(want string, args ...string) {
		t.Helper()
		var out strings.Builder
		err := run(t.Context(), args, &out)
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%q: error %v, want %q", args, err, want)
		}
	}
	if err := os.Mkdir(dist, 0o755); err != nil {
		t.Fatal(err)
	}
	write(plugin, `{"name":"hello","summary":"Says hello","commands":[{"name":"say","summary":"Say hello"}]}`)
	do("no programs", "pack", "--version", "1.0.0", "--plugin", plugin, dist)
	linux := filepath.Join(dist, "ribotic-hello-linux-amd64")
	write(linux, "linux")
	write(filepath.Join(dist, "ribotic-hello-windows-amd64.exe"), "windows")
	do("", "keygen", "--out", key)
	do("exist", "keygen", "--out", key)
	do("", "pack", "--version", "1.0.0", "--plugin", plugin, dist)
	do(manifest.File, "verify", "--key", key+".pub", dist)
	do("", "sign", "--key", key, dist)
	do("", "verify", "--key", key+".pub", dist)
	do("PRIVATE KEY", "verify", "--key", key, dist)
	do("--key or with --repository", "verify", dist)

	write(linux, "other")
	do("is not the program in the manifest", "verify", "--key", key+".pub", dist)
	do("want only programs", "pack", "--version", "1.0.0", "--plugin", plugin, dist) // the signature is in the way
	if err := os.Remove(filepath.Join(dist, "manifest.json.sig")); err != nil {
		t.Fatal(err)
	}
	do("version", "pack", "--version", "v1.0.0", "--plugin", plugin, dist)
	write(filepath.Join(dist, "notes.txt"), "")
	do("want only programs", "pack", "--version", "1.0.0", "--plugin", plugin, dist)
	do("unknown command", "publish")
}
