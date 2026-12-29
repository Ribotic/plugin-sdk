package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLicenses collects those of a small program, with a module that has its own license.
func TestLicenses(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"go.mod":            "module example.com/app\n\ngo 1.27\n\nrequire example.com/lib v1.0.0\n\nreplace example.com/lib => ./lib\n",
		"main.go":           "package main\n\nimport \"example.com/lib/sub\"\n\nfunc main() { sub.F() }\n",
		"LICENSE":           "the license of the app\n",
		"lib/go.mod":        "module example.com/lib\n\ngo 1.27\n",
		"lib/LICENSE.md":    "the license of the library\r\n",
		"lib/NOTICE":        "a notice",
		"lib/sub/sub.go":    "package sub\n\nfunc F() {}\n",
		"lib/sub/COPYING":   "the license of a part",
		"lib/sub/notice.go": "package sub\n",
		"lib/other/LICENSE": "not in the program",
	} {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	t.Setenv("GOWORK", "off")
	t.Setenv("GOFLAGS", "")
	if err := run(t.Context(), []string{"licenses", "--out", "all.txt", "."}, nil); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("all.txt")
	if err != nil {
		t.Fatal(err)
	}
	text, last := string(data), 0
	for _, want := range []string{"This program is example.com/app.", "  example.com/lib v1.0.0\n", "the license of the app",
		"the license of a part", "a notice", "the license of the library\n", "The Go Authors"} {
		if i := strings.Index(text, want); i < 0 {
			t.Errorf("%q is missing in\n%s", want, text)
		} else if want == "the license of the app" {
			last = i
		} else if last > 0 && i < last {
			t.Errorf("%q comes before the license of the app", want)
		}
	}
	for _, not := range []string{"not in the program", "package sub", "\r"} {
		if strings.Contains(text, not) {
			t.Errorf("%q is there", not)
		}
	}

	for _, file := range []string{"lib/LICENSE.md", "lib/NOTICE", "lib/sub/COPYING"} {
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
	}
	if err := run(t.Context(), []string{"licenses", "."}, nil); err == nil || !strings.Contains(err.Error(), "example.com/lib v1.0.0 has no file with a license") {
		t.Errorf("a module without a license: %v", err)
	}
}
