// Package sigstore checks releases that a GitHub Actions workflow signed with its own
// identity. There is no key that can be lost: Sigstore gives the workflow a
// certificate that names the workflow, its repository and the tag, and writes the
// signature to a public log.
//
// It is apart from package trust because it brings many other modules.
package sigstore

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/sigstore/sigstore-go/pkg/bundle"
	"github.com/sigstore/sigstore-go/pkg/fulcio/certificate"
	"github.com/sigstore/sigstore-go/pkg/root"
	"github.com/sigstore/sigstore-go/pkg/tuf"
	"github.com/sigstore/sigstore-go/pkg/verify"

	"github.com/ribotic/plugin-sdk/manifest"
)

const (
	// SignatureFile is the file with the Sigstore bundle of a manifest.
	SignatureFile = "manifest.json.sigstore.json"

	issuer     = "https://token.actions.githubusercontent.com"
	provenance = "https://slsa.dev/provenance/v1"
	github     = "https://github.com/"
	tags       = "refs/tags/v"

	// SDKSigner is the reusable release workflow of this repository.
	SDKSigner = "ribotic/plugin-sdk/.github/workflows/release.yml"
)

// EmbeddedRoot holds the public keys of the public Sigstore instance, as they were
// when this release was made. Sigstore replaces keys now and then: see FetchRoot.
//
//go:embed trusted_root.json
var EmbeddedRoot []byte

// FetchRoot gets the present public keys of Sigstore. The update framework (TUF)
// checks them from a root that is part of this program.
func FetchRoot(ctx context.Context) ([]byte, error) {
	opts := tuf.DefaultOptions().WithContext(ctx)
	opts.DisableLocalCache = true
	r, err := root.FetchTrustedRootWithOptions(opts)
	if err != nil {
		return nil, fmt.Errorf("the public keys of Sigstore: %w", err)
	}
	return r.MarshalJSON()
}

// Workflow is a publisher: releases of one GitHub repository, built and signed by one
// reusable workflow, from a tag that is the version.
type Workflow struct {
	// Root holds the public keys of Sigstore: EmbeddedRoot, or from FetchRoot.
	Root []byte
	// Repository holds the source of the plugin: OWNER/NAME. Capitals do not count in
	// it, as on GitHub, which writes them in a certificate the way the owner did.
	Repository string
	// Signer is the reusable workflow: OWNER/NAME/.github/workflows/FILE. It must
	// be used by a tag that is a version.
	Signer string
}

func (w Workflow) String() string {
	return "the release workflow of " + github + w.Repository
}

// SignatureFile implements trust.Publisher.
func (Workflow) SignatureFile() string { return SignatureFile }

// Verify implements trust.Publisher. It uses no network.
func (w Workflow) Verify(data, signature []byte) (string, error) {
	signed, err := signer(w.Signer, regexp.QuoteMeta(tags)+`[0-9]+\.[0-9]+\.[0-9]+`)
	if err != nil {
		return "", err
	}
	ref, err := w.check(sha256.Sum256(data), manifest.File, signature, signed)
	if err != nil {
		return "", err
	}
	version, ok := strings.CutPrefix(ref, tags)
	if !ok || !manifest.ValidVersion(version) {
		return "", fmt.Errorf("it is signed for %q, which is no tag with a version", ref)
	}
	return version, nil
}

// signer matches the name of a workflow in a certificate, at a git ref that is a pattern.
// GitHub does not look at capitals in a repository, but it does in the path of a file.
func signer(workflow, ref string) (*regexp.Regexp, error) {
	parts := strings.SplitN(workflow, "/", 3)
	if len(parts) != 3 {
		return nil, fmt.Errorf("signer %q: want OWNER/NAME/.github/workflows/FILE", workflow)
	}
	return regexp.Compile("^" + regexp.QuoteMeta(github) + "(?i:" + regexp.QuoteMeta(parts[0]+"/"+parts[1]) + ")" +
		regexp.QuoteMeta("/"+parts[2]+"@") + "(?:" + ref + ")$")
}

// check verifies the bundle for a file, by its digest and name, and returns the git ref
// it was built from.
func (w Workflow) check(sum [sha256.Size]byte, name string, signature []byte, signer *regexp.Regexp) (string, error) {
	if strings.Count(w.Repository, "/") != 1 {
		return "", fmt.Errorf("repository %q: want OWNER/NAME", w.Repository)
	}
	trusted, err := root.NewTrustedRootFromJSON(w.Root)
	if err != nil {
		return "", fmt.Errorf("the public keys of Sigstore: %w", err)
	}
	var b bundle.Bundle
	if err := b.UnmarshalJSON(bytes.TrimSpace(signature)); err != nil {
		return "", fmt.Errorf("the Sigstore bundle: %w", err)
	}
	verifier, err := verify.NewVerifier(trusted, verify.WithSignedCertificateTimestamps(1),
		verify.WithTransparencyLog(1), verify.WithObserverTimestamps(1))
	if err != nil {
		return "", err
	}
	san, err := verify.NewSANMatcher("", signer.String())
	if err != nil {
		return "", err
	}
	iss, err := verify.NewIssuerMatcher(issuer, "")
	if err != nil {
		return "", err
	}
	id, err := verify.NewCertificateIdentity(san, iss, certificate.Extensions{RunnerEnvironment: "github-hosted"})
	if err != nil {
		return "", err
	}
	result, err := verifier.Verify(&b, verify.NewPolicy(verify.WithArtifactDigest("sha256", sum[:]), verify.WithCertificateIdentity(id)))
	if err != nil {
		return "", err
	}
	// Anyone can call the reusable workflow, so the repository is what counts.
	if source := result.Signature.Certificate.SourceRepositoryURI; !strings.EqualFold(source, github+w.Repository) {
		return "", fmt.Errorf("it is signed for the repository %s, not %s", source, github+w.Repository)
	}
	if result.Statement == nil || result.Statement.GetPredicateType() != provenance {
		return "", errors.New("the bundle is no SLSA provenance")
	}
	// The other files of the release are in the same bundle.
	for _, s := range result.Statement.GetSubject() {
		if s.GetDigest()["sha256"] == fmt.Sprintf("%x", sum) && s.GetName() == name {
			return result.Signature.Certificate.SourceRepositoryRef, nil
		}
	}
	return "", fmt.Errorf("the bundle does not name this file %s", name)
}
