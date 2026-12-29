// Package manifest is the description of a plugin release: its name and version,
// the commands that ribotic shows for it, and the SHA-256 of its program for each
// platform. The signature of a release is on this file, so everything ribotic
// believes about a plugin comes from here.
package manifest

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"unicode"
	"unicode/utf8"

	"golang.org/x/mod/semver"
)

const (
	// Schema is the version of this file format.
	Schema = 1
	// Protocol is the version of the way in which ribotic starts a plugin.
	Protocol = 1
	// File is the name of the manifest in a release.
	File = "manifest.json"
	// Host is the name of the ribotic program itself. Its releases have a manifest
	// too, and no plugin can have this name.
	Host = "ribotic"
	// MaxSize is the largest manifest that Parse takes, in bytes.
	MaxSize = 1 << 20

	maxText = 200
)

// Manifest describes one release of a plugin.
type Manifest struct {
	Schema   int    `json:"schema"`
	Protocol int    `json:"protocol"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	Summary  string `json:"summary"`
	// MinHost is the oldest ribotic that can start this plugin.
	MinHost  string    `json:"min_host,omitzero"`
	Commands []Command `json:"commands,omitempty"`
	// Blocked are older versions of this plugin that must not run any more.
	Blocked  []string  `json:"blocked,omitempty"`
	Programs []Program `json:"programs"`
}

// Command is a command of the plugin, for the help of ribotic.
type Command struct {
	Name    string `json:"name"`
	Summary string `json:"summary"`
}

// Program is the program of a plugin for one platform.
type Program struct {
	OS     string `json:"os"`
	Arch   string `json:"arch"`
	File   string `json:"file"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

var (
	reName    = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	reVersion = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$`)
	rePart    = regexp.MustCompile(`^[a-z0-9]+$`)
	reFile    = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*(\.exe)?$`)
	reSHA256  = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// ErrNewer is the error for a manifest that only a newer ribotic understands.
var ErrNewer = errors.New("this needs a newer ribotic: run 'ribotic update'")

// Parse reads a manifest and checks it. It takes no unknown member: a member that
// this release does not know may be one that it must obey.
func Parse(data []byte) (*Manifest, error) {
	if len(data) > MaxSize {
		return nil, fmt.Errorf("the manifest is larger than %d bytes", MaxSize)
	}
	var head struct {
		Schema   int `json:"schema"`
		Protocol int `json:"protocol"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return nil, fmt.Errorf("the manifest: %w", err)
	}
	if head.Schema > Schema {
		return nil, fmt.Errorf("the manifest has schema %d, and this release knows %d: %w", head.Schema, Schema, ErrNewer)
	}
	if head.Protocol > Protocol {
		return nil, fmt.Errorf("the plugin has protocol %d, and this release knows %d: %w", head.Protocol, Protocol, ErrNewer)
	}
	var m Manifest
	if err := json.Unmarshal(data, &m, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("the manifest: %w", err)
	}
	if err := m.Check(); err != nil {
		return nil, fmt.Errorf("the manifest: %w", err)
	}
	return &m, nil
}

// Format returns the manifest as the text of its file, after Check.
func (m *Manifest) Format() ([]byte, error) {
	if err := m.Check(); err != nil {
		return nil, err
	}
	data, err := json.Marshal(m, jsontext.WithIndent("  "))
	return append(data, '\n'), err
}

// Check reports the first thing that is wrong with the manifest.
func (m *Manifest) Check() error {
	switch {
	case m.Schema != Schema:
		return fmt.Errorf("schema %d, want %d", m.Schema, Schema)
	case m.Protocol != Protocol:
		return fmt.Errorf("protocol %d, want %d", m.Protocol, Protocol)
	case !ValidName(m.Name):
		return fmt.Errorf("name %q: want lower case letters, digits and single hyphens", m.Name)
	case !ValidVersion(m.Version):
		return fmt.Errorf("version %q: want a version such as 1.2.3 or 1.2.3-rc.1", m.Version)
	case m.MinHost != "" && !ValidVersion(m.MinHost):
		return fmt.Errorf("min_host %q: want a version such as 1.2.3", m.MinHost)
	case len(m.Programs) == 0:
		return errors.New("no programs")
	}
	if err := checkText("summary", m.Summary); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, c := range m.Commands {
		if !ValidName(c.Name) {
			return fmt.Errorf("command %q: want lower case letters, digits and single hyphens", c.Name)
		}
		if seen[c.Name] {
			return fmt.Errorf("command %q is in it twice", c.Name)
		}
		seen[c.Name] = true
		if err := checkText("the summary of command "+c.Name, c.Summary); err != nil {
			return err
		}
	}
	for _, v := range m.Blocked {
		if !ValidVersion(v) || Compare(v, m.Version) >= 0 {
			return fmt.Errorf("blocked %q: want a version older than %s", v, m.Version)
		}
	}
	return m.checkPrograms()
}

func (m *Manifest) checkPrograms() error {
	platforms, files := map[string]bool{}, map[string]bool{}
	for _, p := range m.Programs {
		platform := p.OS + "/" + p.Arch
		switch {
		case !rePart.MatchString(p.OS) || !rePart.MatchString(p.Arch):
			return fmt.Errorf("program for %q: want an os and an arch such as linux and amd64", platform)
		case !reFile.MatchString(p.File):
			return fmt.Errorf("program for %s: file %q: want a plain file name", platform, p.File)
		case !reSHA256.MatchString(p.SHA256):
			return fmt.Errorf("program for %s: sha256 %q: want 64 hexadecimal digits", platform, p.SHA256)
		case p.Size <= 0:
			return fmt.Errorf("program for %s: size %d", platform, p.Size)
		case platforms[platform]:
			return fmt.Errorf("two programs for %s", platform)
		case files[p.File]:
			return fmt.Errorf("two programs with the file %s", p.File)
		}
		platforms[platform], files[p.File] = true, true
	}
	return nil
}

// checkText refuses text that could do something to a terminal.
func checkText(what, s string) error {
	switch {
	case s == "":
		return fmt.Errorf("%s is empty", what)
	case !utf8.ValidString(s) || utf8.RuneCountInString(s) > maxText:
		return fmt.Errorf("%s: want at most %d characters", what, maxText)
	}
	for _, r := range s {
		if !unicode.IsPrint(r) {
			return fmt.Errorf("%s holds the character %U, which does not print", what, r)
		}
	}
	return nil
}

// Program returns the program for a platform, in the names of Go.
func (m *Manifest) Program(goos, goarch string) (Program, bool) {
	i := slices.IndexFunc(m.Programs, func(p Program) bool { return p.OS == goos && p.Arch == goarch })
	if i < 0 {
		return Program{}, false
	}
	return m.Programs[i], true
}

// ValidName reports whether s can be the name of a plugin or a command.
func ValidName(s string) bool { return len(s) <= 40 && reName.MatchString(s) }

// ValidVersion reports whether s is a version: three numbers, and a pre-release
// after a hyphen if any.
func ValidVersion(s string) bool {
	return len(s) <= 64 && reVersion.MatchString(s) && semver.IsValid("v"+s)
}

// Compare returns -1, 0 or 1 when version a is older than, equal to or newer than b.
func Compare(a, b string) int { return semver.Compare("v"+a, "v"+b) }
