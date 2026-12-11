package policy

import (
	"regexp"
	"slices"
	"strings"
)

var inlineIgnorePattern = regexp.MustCompile(`(?:#|//)\s*firmcode:ignore\s+([A-Za-z0-9._\-]+)\s+reason=(.+)$`)

// InlineIgnore represents a parsed inline suppression directive.
type InlineIgnore struct {
	RuleID string
	Reason string
}

// ParseInlineIgnore extracts a valid inline ignore directive requiring a non-empty reason.
func ParseInlineIgnore(line string) (InlineIgnore, bool) {
	m := inlineIgnorePattern.FindStringSubmatch(strings.TrimSpace(line))
	if len(m) != 3 {
		return InlineIgnore{}, false
	}
	reason := strings.TrimSpace(m[2])
	if reason == "" {
		return InlineIgnore{}, false
	}
	return InlineIgnore{RuleID: m[1], Reason: reason}, true
}

// CanInlineIgnore enforces FirmCode's rule that inline ignore comments
// apply only to warn_on / non-critical rules and never bypass block_on rules.
func CanInlineIgnore(severity string, gate SeverityGate) bool {
	if slices.Contains(gate.BlockOn, severity) {
		return false
	}
	if len(gate.WarnOn) == 0 {
		return severity != "critical" && severity != "high"
	}
	return slices.Contains(gate.WarnOn, severity) || (severity != "critical" && severity != "high")
}
