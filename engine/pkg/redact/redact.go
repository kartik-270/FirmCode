// Package redact scrubs secrets and PII from code snippets before LLM dispatch.
package redact

import (
	"regexp"
	"sort"
)

type rule struct {
	category string
	pattern  *regexp.Regexp
	replace  string
}

var rules = []rule{
	{
		category: "private_key",
		pattern:  regexp.MustCompile(`(?s)-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----.*?-----END [A-Z0-9 ]*PRIVATE KEY-----`),
		replace:  "[REDACTED:PRIVATE_KEY]",
	},
	{
		category: "aws_key",
		pattern:  regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`),
		replace:  "[REDACTED:AWS_KEY]",
	},
	{
		category: "github_token",
		pattern:  regexp.MustCompile(`\b(?:gh[pousr]_[A-Za-z0-9]{20,}|github_pat_[A-Za-z0-9_]{20,})\b`),
		replace:  "[REDACTED:GITHUB_TOKEN]",
	},
	{
		category: "jwt",
		pattern:  regexp.MustCompile(`\beyJ[A-Za-z0-9_-]{8,}\.eyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\b`),
		replace:  "[REDACTED:JWT]",
	},
	{
		category: "bearer_token",
		pattern:  regexp.MustCompile(`(?i)(Bearer\s+)[A-Za-z0-9._\-]{12,}`),
		replace:  "${1}[REDACTED:TOKEN]",
	},
	{
		category: "secret_assignment",
		pattern:  regexp.MustCompile(`(?i)((?:api_?key|secret|password|passwd|token|auth_?token)\s*[:=]\s*["'])([^"'\n]{6,})(["'])`),
		replace:  "${1}[REDACTED:SECRET]${3}",
	},
	{
		category: "email",
		pattern:  regexp.MustCompile(`\b[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}\b`),
		replace:  "[REDACTED:EMAIL]",
	},
	{
		category: "ipv4",
		pattern:  regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`),
		replace:  "[REDACTED:IP]",
	},
}

// Result holds the sanitized text and redaction telemetry.
type Result struct {
	Redacted   string
	Count      int
	Categories []string
}

// Scrub removes secrets and PII literals from input text.
func Scrub(input string) Result {
	out := input
	count := 0
	seen := make(map[string]struct{})

	for _, r := range rules {
		matches := r.pattern.FindAllStringIndex(out, -1)
		if len(matches) == 0 {
			continue
		}
		count += len(matches)
		seen[r.category] = struct{}{}
		out = r.pattern.ReplaceAllString(out, r.replace)
	}

	cats := make([]string, 0, len(seen))
	for c := range seen {
		cats = append(cats, c)
	}
	sort.Strings(cats)
	return Result{Redacted: out, Count: count, Categories: cats}
}
