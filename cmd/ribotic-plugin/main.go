// Command ribotic-plugin makes and checks the release of a ribotic plugin.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ribotic/plugin-sdk/manifest"
	"github.com/ribotic/plugin-sdk/sigstore"
	"github.com/ribotic/plugin-sdk/trust"
)

const usage = `ribotic-plugin makes and checks the release of a ribotic plugin.

Usage: ribotic-plugin COMMAND [flags]

Commands:
  keygen --out FILE             write a new private key to FILE, and its public key to FILE.pub
  pack --version V [DIR]        write DIR/manifest.json for the programs in DIR
       [--plugin FILE]          the description of the plugin (default plugin.json)
  sign --key FILE [DIR]         sign DIR/manifest.json with a private key
  verify --key FILE.pub [DIR]   check the signature and every program in DIR
  verify --repository R [DIR]   the same, for a release of the GitHub repository R
       [--signer WORKFLOW]      the reusable workflow that signed it
  licenses [--out FILE] PACKAGE
                                collect the licenses of all that is in a Go program;
                                without PACKAGE, print those of ribotic-plugin

DIR is dist by default. It holds ribotic-NAME-OS-ARCH for each platform, with .exe for
windows.
`

func main() {
	if err := run(context.Background(), os.Args[1:], os.Stdout); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Print(usage)
			return
		}
		fmt.Fprintln(os.Stderr, "ribotic-plugin:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	if len(args) == 0 {
		return flag.ErrHelp
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	key := fs.String("key", "", "")
	file := fs.String("out", "", "")
	version := fs.String("version", "", "")
	plugin := fs.String("plugin", "plugin.json", "")
	repository := fs.String("repository", "", "")
	signer := fs.String("signer", sigstore.SDKSigner, "")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	if args[0] == "licenses" {
		if fs.NArg() > 1 {
			return errors.New("licenses takes one Go package, and flags come before it")
		}
		return licenses(ctx, fs.Arg(0), *file, out)
	}
	dir := "dist"
	switch fs.NArg() {
	case 0:
	case 1:
		dir = fs.Arg(0)
	default:
		return fmt.Errorf("%s takes one directory, and flags come before it", args[0])
	}
	switch args[0] {
	case "keygen":
		return keygen(*file, out)
	case "pack":
		return pack(dir, *plugin, *version, out)
	case "sign":
		return sign(dir, *key, out)
	case "verify":
		return check(ctx, dir, *key, *repository, *signer, out)
	case "help", "-h", "--help":
		return flag.ErrHelp
	}
	return fmt.Errorf("unknown command %q; 'ribotic-plugin help' lists them", args[0])
}

func keygen(file string, out io.Writer) error {
	if file == "" {
		return errors.New("keygen: name the file of the private key with --out")
	}
	k, err := trust.GenerateKey()
	if err != nil {
		return err
	}
	secret, err := k.PEM()
	if err != nil {
		return err
	}
	// O_EXCL: a key that exists may be the only one of its kind.
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.Write(secret); err != nil {
		return errors.Join(err, f.Close())
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.WriteFile(file+".pub", k.Public().PEM(), 0o644); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s  the private key: keep it secret, and out of git\n%s.pub  the public key, %s\n", file, file, k.Public().Fingerprint())
	return err
}

// description is plugin.json: what an author writes about a plugin.
type description struct {
	Name     string             `json:"name"`
	Summary  string             `json:"summary"`
	MinHost  string             `json:"min_host"`
	Commands []manifest.Command `json:"commands"`
	Blocked  []string           `json:"blocked"`
}

func pack(dir, plugin, version string, out io.Writer) error {
	data, err := os.ReadFile(plugin)
	if err != nil {
		return err
	}
	var d description
	if err := json.Unmarshal(data, &d, json.RejectUnknownMembers(true)); err != nil {
		return fmt.Errorf("%s: %w", plugin, err)
	}
	m := manifest.Manifest{Schema: manifest.Schema, Protocol: manifest.Protocol, Name: d.Name, Version: version,
		Summary: d.Summary, MinHost: d.MinHost, Commands: d.Commands, Blocked: d.Blocked}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	prefix := manifest.Host + "-"
	if d.Name != manifest.Host {
		prefix += d.Name + "-"
	}
	for _, e := range entries {
		if e.Name() == manifest.File {
			continue // of an earlier run
		}
		platform, ok := strings.CutPrefix(e.Name(), prefix)
		goos, arch, ok2 := strings.Cut(strings.TrimSuffix(platform, ".exe"), "-")
		if !ok || !ok2 || !e.Type().IsRegular() || (goos == "windows") != strings.HasSuffix(platform, ".exe") {
			return fmt.Errorf("%s: want only programs named %sOS-ARCH, with .exe for windows", filepath.Join(dir, e.Name()), prefix)
		}
		sum, size, err := digest(filepath.Join(dir, e.Name()))
		if err != nil {
			return err
		}
		m.Programs = append(m.Programs, manifest.Program{OS: goos, Arch: arch, File: e.Name(), Size: size, SHA256: sum})
	}
	text, err := m.Format()
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, manifest.File), text, 0o644); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s %s: %d programs in %s\n", m.Name, m.Version, len(m.Programs), filepath.Join(dir, manifest.File))
	return err
}

func sign(dir, key string, out io.Writer) error {
	if key == "" {
		return errors.New("sign: name the private key with --key")
	}
	secret, err := os.ReadFile(key)
	if err != nil {
		return err
	}
	k, err := trust.ParsePrivateKey(secret)
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, manifest.File))
	if err != nil {
		return err
	}
	if _, err := manifest.Parse(data); err != nil {
		return err
	}
	file := filepath.Join(dir, trust.KeySignatureFile)
	if err := os.WriteFile(file, k.Sign(data), 0o644); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "%s: signed with %s\n", file, k.Public().Fingerprint())
	return err
}

func check(ctx context.Context, dir, key, repository, signer string, out io.Writer) error {
	var p trust.Publisher
	switch {
	case (key == "") == (repository == ""):
		return errors.New("verify: name the publisher with --key or with --repository")
	case key != "":
		data, err := os.ReadFile(key)
		if err != nil {
			return err
		}
		if p, err = trust.ParseKey(data); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
	default:
		root, err := sigstore.FetchRoot(ctx)
		if err != nil {
			return err
		}
		p = sigstore.Workflow{Root: root, Repository: repository, Signer: signer}
	}
	data, err := os.ReadFile(filepath.Join(dir, manifest.File))
	if err != nil {
		return err
	}
	signature, err := os.ReadFile(filepath.Join(dir, p.SignatureFile()))
	if err != nil {
		return err
	}
	m, err := trust.Open(p, data, signature)
	if err != nil {
		return err
	}
	for _, program := range m.Programs {
		sum, size, err := digest(filepath.Join(dir, program.File))
		if err != nil {
			return err
		}
		if sum != program.SHA256 || size != program.Size {
			return fmt.Errorf("%s is not the program in the manifest", program.File)
		}
	}
	_, err = fmt.Fprintf(out, "%s %s: signed by %s, %d programs as in the manifest\n", m.Name, m.Version, p, len(m.Programs))
	return err
}

func digest(file string) (sum string, size int64, err error) {
	f, err := os.Open(file)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	size, err = io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), size, err
}
