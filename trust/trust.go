// Package trust decides whether a release comes from a publisher that the user
// trusts. A release is a manifest with a signature; the signature is on the bytes of
// the manifest, and the manifest holds the SHA-256 of the programs.
package trust

import (
	"fmt"

	"github.com/ribotic/plugin-sdk/manifest"
)

// Publisher checks the signatures of one publisher.
type Publisher interface {
	// SignatureFile is the name of the file next to the manifest that holds the
	// signature.
	SignatureFile() string
	// Verify checks that this publisher signed these bytes. The version is the one
	// that the signature names itself, or empty when it names none.
	Verify(manifest, signature []byte) (version string, err error)
	// String describes the publisher to a user.
	String() string
}

// Open checks the signature of a manifest and then reads it. No part of a manifest
// is used before its signature is checked.
func Open(p Publisher, data, signature []byte) (*manifest.Manifest, error) {
	version, err := p.Verify(data, signature)
	if err != nil {
		return nil, fmt.Errorf("the manifest is not signed by %s: %w", p, err)
	}
	m, err := manifest.Parse(data)
	if err != nil {
		return nil, err
	}
	if version != "" && version != m.Version {
		return nil, fmt.Errorf("the manifest says version %s, and its signature is for %s", m.Version, version)
	}
	return m, nil
}
