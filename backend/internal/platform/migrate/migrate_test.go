package migrate

import (
	"encoding/base64"
	"regexp"
	"testing"
)

func TestScramVerifierFormat(t *testing.T) {
	re := regexp.MustCompile(`^SCRAM-SHA-256\$4096:([A-Za-z0-9+/=]+)\$([A-Za-z0-9+/=]+):([A-Za-z0-9+/=]+)$`)
	a, err := scramVerifier(`it's "q" pw`)
	if err != nil {
		t.Fatal(err)
	}
	m := re.FindStringSubmatch(a)
	if m == nil {
		t.Fatalf("verifier %q does not match the PostgreSQL format", a)
	}
	for i, want := range []int{16, 32, 32} {
		b, err := base64.StdEncoding.DecodeString(m[i+1])
		if err != nil || len(b) != want {
			t.Fatalf("part %d: %d bytes, err %v; want %d bytes", i, len(b), err, want)
		}
	}
	b, _ := scramVerifier(`it's "q" pw`)
	if a == b {
		t.Fatal("two verifiers for the same password share a salt")
	}
}
