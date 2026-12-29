package main

import (
	"bytes"
	"cmp"
	"context"
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// The licenses of ribotic-plugin itself.
//
//go:generate go run . licenses --out licenses.txt .
//go:embed licenses.txt
var ownLicenses string

// platforms are those of a release; each can bring its own modules.
var platforms = []string{"linux/amd64", "linux/arm64", "darwin/arm64", "windows/amd64"}

var licenseFile = regexp.MustCompile(`(?i)^(licen[sc]e|copying|copyright|notice|patents)([-._].*)?$`)

// goPackage is what 'go list' says of a package.
type goPackage struct {
	Dir      string
	Standard bool
	Module   *struct {
		Path, Version, Dir string
		Main               bool
	}
}

// licenses writes the licenses of everything in the program of a Go package. Most ask for
// their text to go with the program, and a plugin is one file, so it has to carry them.
func licenses(ctx context.Context, pkg, file string, out io.Writer) error {
	if pkg == "" {
		_, err := fmt.Fprint(out, ownLicenses)
		return err
	}
	texts, err := collect(ctx, pkg)
	if err != nil {
		return err
	}
	if file == "" {
		_, err := out.Write(texts)
		return err
	}
	return os.WriteFile(file, texts, 0o644)
}

func collect(ctx context.Context, pkg string) ([]byte, error) {
	root, err := goCommand(ctx, "", "env", "GOROOT")
	if err != nil {
		return nil, err
	}
	const standard = "the Go standard library"
	users := map[string]map[string]bool{} // by text, the modules with it
	found := map[string]bool{}            // the modules, and whether one of their files was found
	main := ""
	add := func(module, dir string) error {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, e := range entries {
			// A Go file such as license.go is code.
			if e.IsDir() || !licenseFile.MatchString(e.Name()) || filepath.Ext(e.Name()) == ".go" {
				continue
			}
			data, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				return err
			}
			text := strings.Trim(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
			if users[text] == nil {
				users[text] = map[string]bool{}
			}
			users[text][module] = true
			found[module] = true
		}
		return nil
	}
	seen := map[string]bool{}
	for _, platform := range platforms {
		data, err := goCommand(ctx, platform, "list", "-deps", "-json=Dir,Standard,Module", pkg)
		if err != nil {
			return nil, err
		}
		for d := jsontext.NewDecoder(bytes.NewReader(data)); ; {
			var p goPackage
			if err := json.UnmarshalDecode(d, &p); errors.Is(err, io.EOF) {
				break
			} else if err != nil {
				return nil, err
			}
			module, top, dir := standard, strings.TrimSpace(string(root)), ""
			if !p.Standard {
				if p.Module == nil {
					return nil, fmt.Errorf("%s belongs to no module", p.Dir)
				}
				module, top, dir = strings.TrimSpace(p.Module.Path+" "+p.Module.Version), p.Module.Dir, p.Dir
				if p.Module.Main {
					main = p.Module.Path
					module = main
				}
			}
			if _, ok := found[module]; !ok {
				found[module] = false
			}
			// A directory in a module can have a license of its own.
			for dir = cmp.Or(dir, top); !seen[dir]; dir = filepath.Dir(dir) {
				seen[dir] = true
				if err := add(module, dir); err != nil {
					return nil, err
				}
				if dir == top {
					break
				}
			}
		}
	}
	for module, ok := range found {
		if !ok {
			return nil, fmt.Errorf("%s has no file with a license", module)
		}
	}

	var b bytes.Buffer
	fmt.Fprintf(&b, "This program is %s. It contains the software below, under the licenses that follow.\n"+
		"The source of a module is at https://proxy.golang.org/MODULE/@v/VERSION.zip.\n\n", main)
	for _, module := range slices.Sorted(maps.Keys(found)) {
		fmt.Fprintf(&b, "  %s\n", module)
	}
	type section struct{ names, text string }
	var sections []section
	for text, modules := range users {
		sections = append(sections, section{strings.Join(slices.Sorted(maps.Keys(modules)), "\n"), text})
	}
	slices.SortFunc(sections, func(x, y section) int {
		own := func(s section) int { // the license of the program itself comes first
			if slices.Contains(strings.Split(s.names, "\n"), main) {
				return 0
			}
			return 1
		}
		return cmp.Or(cmp.Compare(own(x), own(y)), cmp.Compare(x.names, y.names), cmp.Compare(x.text, y.text))
	})
	line := strings.Repeat("=", 80)
	for _, s := range sections {
		fmt.Fprintf(&b, "\n%s\n%s\n%s\n\n%s\n", line, s.names, line, s.text)
	}
	return b.Bytes(), nil
}

func goCommand(ctx context.Context, platform string, args ...string) ([]byte, error) {
	c := exec.CommandContext(ctx, "go", args...)
	c.Env = append(os.Environ(), "CGO_ENABLED=0")
	if system, arch, ok := strings.Cut(platform, "/"); ok {
		c.Env = append(c.Env, "GOOS="+system, "GOARCH="+arch)
	}
	c.Stderr = os.Stderr
	data, err := c.Output()
	if err != nil {
		return nil, fmt.Errorf("go %s: %w", args[0], err)
	}
	return data, nil
}
