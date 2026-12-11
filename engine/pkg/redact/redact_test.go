package redact

import (
	"strings"
	"testing"
)

func TestScrubSecretsAndPII(t *testing.T) {
	input := `
const awsKey = "AKIAIOSFODNN7EXAMPLE";
const gh = "ghp_1234567890abcdef1234567890abcdef1234";
const email = "alice@internal.corp.com";
const host = "10.0.14.25";
const apiKey = "super_secret_value_12345";
`
	res := Scrub(input)
	for _, leaked := range []string{
		"AKIAIOSFODNN7EXAMPLE",
		"ghp_1234567890abcdef1234567890abcdef1234",
		"alice@internal.corp.com",
		"10.0.14.25",
		"super_secret_value_12345",
	} {
		if strings.Contains(res.Redacted, leaked) {
			t.Fatalf("expected %q to be redacted, got:\n%s", leaked, res.Redacted)
		}
	}
	if res.Count < 5 {
		t.Fatalf("expected at least 5 redactions, got %d", res.Count)
	}
}
