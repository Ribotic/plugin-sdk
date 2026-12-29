package trust

import (
	"errors"
	"strings"
	"testing"

	"github.com/ribotic/plugin-sdk/manifest"
)

func release(t *testing.T) (PrivateKey, []byte) {
	t.Helper()
	k, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	m := manifest.Manifest{Schema: 1, Protocol: 1, Name: "hello", Version: "1.2.0", Summary: "Says hello",
		Programs: []manifest.Program{{OS: "linux", Arch: "amd64", File: "ribotic-hello-linux-amd64", Size: 1, SHA256: strings.Repeat("0", 64)}}}
	data, err := m.Format()
	if err != nil {
		t.Fatal(err)
	}
	return k, data
}

func TestOpen(t *testing.T) {
	k, data := release(t)
	m, err := Open(k.Public(), data, k.Sign(data))
	if err != nil || m.Name != "hello" {
		t.Fatalf("%+v, %v", m, err)
	}
	other, _ := release(t)
	changed := []byte(strings.Replace(string(data), "1.2.0", "1.3.0", 1))
	for name, tt := range map[string]struct {
		publisher       Publisher
		data, signature []byte
	}{
		"another key":        {other.Public(), data, k.Sign(data)},
		"a changed manifest": {k.Public(), changed, k.Sign(data)},
		"no signature":       {k.Public(), data, nil},
		"not base64":         {k.Public(), data, []byte("signature")},
		"no key":             {Key{}, data, k.Sign(data)},
	} {
		if _, err := Open(tt.publisher, tt.data, tt.signature); err == nil || !strings.Contains(err.Error(), "is not signed by") {
			t.Errorf("%s: error %v", name, err)
		}
	}
}

// named is a publisher whose signature names a version.
type named string

func (n named) SignatureFile() string              { return "" }
func (n named) String() string                     { return "a test" }
func (n named) Verify(_, _ []byte) (string, error) { return string(n), nil }

func TestOpenVersion(t *testing.T) {
	_, data := release(t)
	if _, err := Open(named("1.2.0"), data, nil); err != nil {
		t.Error(err)
	}
	if _, err := Open(named("1.1.0"), data, nil); err == nil || !strings.Contains(err.Error(), "its signature is for 1.1.0") {
		t.Errorf("error %v", err)
	}
	if _, err := Open(named(""), []byte(`{"schema":2,"protocol":1}`), nil); !errors.Is(err, manifest.ErrNewer) {
		t.Errorf("error %v", err)
	}
}

func TestKeyFiles(t *testing.T) {
	k, data := release(t)
	secret, err := k.PEM()
	if err != nil {
		t.Fatal(err)
	}
	private, err := ParsePrivateKey(secret)
	if err != nil {
		t.Fatal(err)
	}
	public, err := ParseKey(k.Public().PEM())
	if err != nil || public.Fingerprint() != k.Public().Fingerprint() {
		t.Fatalf("%v, %v", public, err)
	}
	if _, err := Open(public, data, private.Sign(data)); err != nil {
		t.Error(err)
	}
	// A private key given as a public one: the error must not show it.
	if _, err := ParseKey(secret); err == nil || strings.Contains(err.Error(), strings.Split(string(secret), "\n")[1]) {
		t.Errorf("error %v", err)
	}
	if _, err := ParseKey(append(k.Public().PEM(), k.Public().PEM()...)); err == nil {
		t.Error("two keys in a file")
	}
	// An RSA key, which this package does not use.
	if _, err := ParseKey([]byte("-----BEGIN PUBLIC KEY-----\nMFwwDQYJKoZIhvcNAQEBBQADSwAwSAJBALmHxdlwL1xD4nGGkqOPnFvgFcGqLZ7Y\nIRgtwpvWqbMvIjmjQmRvGSf0hGJBVlIDzEuLDcgCDsyUcXfeZYpv7ZkCAwEAAQ==\n-----END PUBLIC KEY-----\n")); err == nil {
		t.Error("an RSA key")
	}
}
