package sigstore

import (
	"bytes"
	"encoding/hex"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/ribotic/plugin-sdk/trust"
)

var _ trust.Publisher = Workflow{}

// attested is a file in a bundle, and who is asked to have signed it.
type attested struct {
	repository, file, sum, signer string
	bundle                        []byte
}

// fixture is the provenance of GitHub's own command line tool, from its public release
// 2.108.0: real certificates, for a real workflow.
func fixture(t *testing.T) attested {
	t.Helper()
	bundle, err := os.ReadFile("testdata/github-cli-2.108.0.sigstore.json")
	if err != nil {
		t.Fatal(err)
	}
	return attested{
		repository: "cli/cli",
		file:       "gh_2.108.0_linux_amd64.tar.gz",
		sum:        "09e70fd99387e52be0194131aafbac111d3404970ccc0a936f77654bba5f691e",
		signer:     `^https://github\.com/cli/cli/\.github/workflows/deployment\.yml@refs/heads/trunk$`,
		bundle:     bundle,
	}
}

func (a attested) check(t *testing.T) (string, error) {
	t.Helper()
	var sum [32]byte
	if n, err := hex.Decode(sum[:], []byte(a.sum)); err != nil || n != len(sum) {
		t.Fatalf("%d %v", n, err)
	}
	return Workflow{Root: EmbeddedRoot, Repository: a.repository}.check(sum, a.file, a.bundle, regexp.MustCompile(a.signer))
}

func TestCheck(t *testing.T) {
	ref, err := fixture(t).check(t)
	if err != nil || ref != "refs/heads/trunk" {
		t.Fatalf("%q, %v", ref, err)
	}
	for name, tt := range map[string]struct {
		change func(*attested)
		err    string
	}{
		"another repository": {func(a *attested) { a.repository = "cli/other" }, "SourceRepositoryURI"},
		"another workflow":   {func(a *attested) { a.signer = "^https://github.com/cli/cli/.github/workflows/other.yml" }, "SAN value"},
		"another file":       {func(a *attested) { a.sum = strings.Repeat("ab", 32) }, "digest does not match"},
		"another file name":  {func(a *attested) { a.file = "manifest.json" }, "does not name this file manifest.json"},
		"no repository":      {func(a *attested) { a.repository = "" }, "want OWNER/NAME"},
		"no bundle":          {func(a *attested) { a.bundle = []byte("{}") }, "the Sigstore bundle"},
		"no signature":       {func(a *attested) { a.bundle = cut(a.bundle, `"signatures":[`, `]`) }, "ignature"},
		"no log entry":       {func(a *attested) { a.bundle = cut(a.bundle, `"tlogEntries":[`, `],"timestamp`) }, "log"},
		"a statement of others": {func(a *attested) {
			a.bundle = bytes.Replace(a.bundle, []byte(`"payload":"eyJ`), []byte(`"payload":"eyK`), 1)
		}, "does not match"},
	} {
		t.Run(name, func(t *testing.T) {
			a := fixture(t)
			before := a.bundle
			tt.change(&a)
			if unchanged := bytes.Equal(before, a.bundle); unchanged && (strings.HasPrefix(name, "no ") || strings.HasPrefix(name, "a statement")) && name != "no repository" {
				t.Fatal("the bundle is as it was")
			}
			_, err := a.check(t)
			t.Log(err)
			if err == nil || !strings.Contains(err.Error(), tt.err) {
				t.Errorf("want %q", tt.err)
			}
		})
	}
}

// cut empties what is between two texts.
func cut(b []byte, from, to string) []byte {
	head, rest, ok := bytes.Cut(b, []byte(from))
	if !ok {
		return b
	}
	i := bytes.Index(rest, []byte(to))
	if i < 0 {
		return b
	}
	return bytes.Join([][]byte{head, []byte(from), rest[i:]}, nil)
}

// TestVerifySigner checks that a genuine signature of a workflow that is not the
// release workflow is refused.
func TestVerifySigner(t *testing.T) {
	a := fixture(t)
	w := Workflow{Root: EmbeddedRoot, Repository: a.repository, Signer: "cli/cli/.github/workflows/deployment.yml"}
	if v, err := w.Verify([]byte("{}"), a.bundle); err == nil {
		t.Errorf("accepted, version %q", v)
	}
}
