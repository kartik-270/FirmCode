package finding

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
)

// ComputeFingerprint generates a line-number-independent stable fingerprint
// from ruleID, normalized snippet whitespace, and enclosing symbol.
func ComputeFingerprint(ruleID, snippet, enclosingSymbol string) string {
	normalized := strings.Join(strings.Fields(snippet), " ")
	h := sha256.Sum256([]byte(ruleID + "\n" + strings.TrimSpace(enclosingSymbol) + "\n" + normalized))
	return "fp_" + hex.EncodeToString(h[:8])
}

// IsBlocking returns true when a finding's severity falls inside block_on
// and is not strictly pre-existing when onlyNew is enabled.
func IsBlocking(f Finding, blockOn []string, onlyNew bool) bool {
	if onlyNew && f.IntroducedIn == "base" {
		return false
	}
	return slices.Contains(blockOn, string(f.Severity))
}
