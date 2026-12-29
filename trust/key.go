package trust

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
)

// KeySignatureFile is the file with the signature of a Key: 64 bytes, in base64.
const KeySignatureFile = "manifest.json.sig"

const (
	publicType  = "PUBLIC KEY"
	privateType = "PRIVATE KEY"
)

// Key is a publisher with an Ed25519 key of its own, for plugins in development and
// for tools within a company.
type Key struct{ public ed25519.PublicKey }

// ParseKey reads a public key: PEM, as 'ribotic-plugin keygen' and OpenSSL write it.
func ParseKey(data []byte) (Key, error) {
	der, err := decode(data, publicType)
	if err != nil {
		return Key{}, err
	}
	k, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return Key{}, fmt.Errorf("the public key: %w", err)
	}
	public, ok := k.(ed25519.PublicKey)
	if !ok {
		return Key{}, fmt.Errorf("the public key is a %T, want Ed25519", k)
	}
	return Key{public}, nil
}

// PEM returns the key as ParseKey reads it.
func (k Key) PEM() []byte {
	der, err := x509.MarshalPKIXPublicKey(k.public)
	if err != nil {
		panic(err) // an Ed25519 key always has this form
	}
	return pem.EncodeToMemory(&pem.Block{Type: publicType, Bytes: der})
}

// Fingerprint is a short name for the key, to compare with the publisher.
func (k Key) Fingerprint() string {
	sum := sha256.Sum256(k.public)
	return "ed25519:" + hex.EncodeToString(sum[:16])
}

func (k Key) String() string { return "the key " + k.Fingerprint() }

// SignatureFile implements Publisher.
func (Key) SignatureFile() string { return KeySignatureFile }

// Verify implements Publisher. A signature of a key names no version.
func (k Key) Verify(manifest, signature []byte) (string, error) {
	sig, err := base64.StdEncoding.Strict().DecodeString(string(bytes.TrimSpace(signature)))
	if err != nil {
		return "", fmt.Errorf("the signature is not base64: %w", err)
	}
	if len(k.public) != ed25519.PublicKeySize || !ed25519.Verify(k.public, manifest, sig) {
		return "", errors.New("the signature is not of this key, or the manifest was changed")
	}
	return "", nil
}

// PrivateKey signs manifests.
type PrivateKey struct{ private ed25519.PrivateKey }

// GenerateKey makes a new key.
func GenerateKey() (PrivateKey, error) {
	_, private, err := ed25519.GenerateKey(nil)
	return PrivateKey{private}, err
}

// ParsePrivateKey reads a private key: PEM in the PKCS #8 form.
func ParsePrivateKey(data []byte) (PrivateKey, error) {
	der, err := decode(data, privateType)
	if err != nil {
		return PrivateKey{}, err
	}
	k, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return PrivateKey{}, errors.New("the private key is damaged")
	}
	private, ok := k.(ed25519.PrivateKey)
	if !ok {
		return PrivateKey{}, fmt.Errorf("the private key is a %T, want Ed25519", k)
	}
	return PrivateKey{private}, nil
}

// PEM returns the key as ParsePrivateKey reads it. It is a secret.
func (k PrivateKey) PEM() ([]byte, error) {
	der, err := x509.MarshalPKCS8PrivateKey(k.private)
	if err != nil {
		return nil, err
	}
	return pem.EncodeToMemory(&pem.Block{Type: privateType, Bytes: der}), nil
}

// Public returns the public half.
func (k PrivateKey) Public() Key { return Key{k.private.Public().(ed25519.PublicKey)} }

// Sign returns the text of the signature file of a manifest.
func (k PrivateKey) Sign(manifest []byte) []byte {
	return []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(k.private, manifest)) + "\n")
}

// decode returns the only PEM block in data. It names no part of the input in an
// error, because that may be a private key.
func decode(data []byte, want string) ([]byte, error) {
	block, rest := pem.Decode(data)
	switch {
	case block == nil:
		return nil, fmt.Errorf("no PEM block %q", want)
	case block.Type != want:
		return nil, fmt.Errorf("a PEM block %q, want %q", block.Type, want)
	case len(bytes.TrimSpace(rest)) != 0:
		return nil, errors.New("more than one key in the file")
	}
	return block.Bytes, nil
}
