package manifest

import (
	"errors"
	"strings"
	"testing"
)

const valid = `{"schema":1,"protocol":1,"name":"hello","version":"1.2.0","summary":"Says hello",
"min_host":"0.1.0","commands":[{"name":"say","summary":"Say hello"}],"blocked":["1.1.0"],
"programs":[{"os":"linux","arch":"amd64","file":"ribotic-hello-linux-amd64","size":5,"sha256":"` + sum + `"},
{"os":"windows","arch":"amd64","file":"ribotic-hello-windows-amd64.exe","size":5,"sha256":"` + sum + `"}]}`

const sum = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"

func TestParse(t *testing.T) {
	m, err := Parse([]byte(valid))
	if err != nil {
		t.Fatal(err)
	}
	if p, ok := m.Program("windows", "amd64"); !ok || p.File != "ribotic-hello-windows-amd64.exe" {
		t.Errorf("%+v %v", p, ok)
	}
	if _, ok := m.Program("plan9", "amd64"); ok {
		t.Error("a program for plan9")
	}
	data, err := m.Format()
	if err != nil {
		t.Fatal(err)
	}
	if again, err := Parse(data); err != nil || again.Version != m.Version || len(again.Programs) != 2 {
		t.Errorf("%+v, %v", again, err)
	}
}

func TestParseRefuses(t *testing.T) {
	for _, tt := range []struct{ from, to, err string }{
		{`"name":"hello"`, `"name":"../hello"`, "name"},
		{`"name":"hello"`, `"name":"Hello"`, "name"},
		{`"version":"1.2.0"`, `"version":"v1.2.0"`, "version"},
		{`"version":"1.2.0"`, `"version":"01.2.0"`, "version"},
		{`"version":"1.2.0"`, `"version":"1.2.0/.."`, "version"},
		{`"summary":"Says hello"`, `"summary":"Says \u001b[31mhello"`, "does not print"},
		{`"summary":"Say hello"`, `"summary":"Say\nhello"`, "does not print"},
		{`"summary":"Says hello"`, `"summary":""`, "empty"},
		{`"file":"ribotic-hello-linux-amd64"`, `"file":"../ribotic"`, "plain file name"},
		{`"file":"ribotic-hello-linux-amd64"`, `"file":"a\\b"`, "plain file name"},
		{`"file":"ribotic-hello-linux-amd64"`, `"file":"ribotic-hello-windows-amd64.exe"`, "two programs with the file"},
		{`"os":"windows"`, `"os":"linux"`, "two programs for"},
		{`"sha256":"2c`, `"sha256":"2C`, "sha256"},
		{`"size":5`, `"size":-5`, "size"},
		{`"blocked":["1.1.0"]`, `"blocked":["1.2.0"]`, "older than"},
		{`"min_host":"0.1.0"`, `"min_host":"new"`, "min_host"},
		{`"min_host":"0.1.0"`, `"needs_root":true`, "needs_root"},
		{`"name":"hello"`, `"name":"hello","name":"image"`, "duplicate"},
		{`"commands":[`, `"commands":[{"name":"say","summary":"Twice"},`, "twice"},
	} {
		text := strings.Replace(valid, tt.from, tt.to, 1)
		if text == valid {
			t.Fatalf("%s is not in the manifest", tt.from)
		}
		if _, err := Parse([]byte(text)); err == nil || !strings.Contains(err.Error(), tt.err) {
			t.Errorf("%s: error %v, want %q", tt.to, err, tt.err)
		}
	}
	for _, newer := range []string{`"schema":2`, `"protocol":2`} {
		text := strings.Replace(valid, strings.Replace(newer, "2", "1", 1), newer+`,"later":true`, 1)
		if _, err := Parse([]byte(text)); !errors.Is(err, ErrNewer) {
			t.Errorf("%s: error %v, want ErrNewer", newer, err)
		}
	}
	if _, err := Parse(make([]byte, MaxSize+1)); err == nil {
		t.Error("a manifest that is too large")
	}
}

func TestCompare(t *testing.T) {
	for _, tt := range []struct {
		a, b string
		want int
	}{{"1.10.0", "1.9.0", 1}, {"1.0.0-rc.1", "1.0.0", -1}, {"1.0.0", "1.0.0", 0}} {
		if got := Compare(tt.a, tt.b); got != tt.want {
			t.Errorf("%s %s: %d", tt.a, tt.b, got)
		}
	}
}
