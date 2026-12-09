// Package policy defines the schema for Git-managed guardline.yml policy files.
package policy

// Policy represents the root configuration loaded from guardline.yml.
type Policy struct {
	Version      int           `json:"version" yaml:"version"`
	Scope        ScopeConfig   `json:"scope" yaml:"scope"`
	Scans        ScansConfig   `json:"scans" yaml:"scans"`
	SeverityGate SeverityGate  `json:"severity_gate" yaml:"severity_gate"`
	Secrets      SecretsConfig `json:"secrets" yaml:"secrets"`
	Autofix      AutofixConfig `json:"autofix" yaml:"autofix"`
	AIReview     AIReviewConfig `json:"ai_review" yaml:"ai_review"`
	Agents       AgentsConfig  `json:"agents" yaml:"agents"`
	Ignores      []IgnoreRule  `json:"ignores,omitempty" yaml:"ignores,omitempty"`
}

// ScopeConfig controls included/excluded paths, languages, and dependency cone depth.
type ScopeConfig struct {
	Include             []string `json:"include" yaml:"include"`
	Exclude             []string `json:"exclude" yaml:"exclude"`
	Languages           []string `json:"languages,omitempty" yaml:"languages,omitempty"`
	DependencyConeDepth int      `json:"dependency_cone_depth" yaml:"dependency_cone_depth"`
}

// ScansConfig maps trigger types to enabled scan categories.
type ScansConfig struct {
	OnPR          []string `json:"on_pr" yaml:"on_pr"`
	OnPushDefault []string `json:"on_push_default" yaml:"on_push_default"`
}

// SeverityGate defines merge-blocking thresholds.
type SeverityGate struct {
	BlockOn               []string `json:"block_on" yaml:"block_on"`
	WarnOn                []string `json:"warn_on" yaml:"warn_on"`
	OnlyNewFindings       bool     `json:"only_new_findings" yaml:"only_new_findings"`
	RequireVerifiedFixFor []string `json:"require_verified_fix_for,omitempty" yaml:"require_verified_fix_for,omitempty"`
}

// SecretsConfig controls secret detection and opt-in liveness checks.
type SecretsConfig struct {
	Block          bool `json:"block" yaml:"block"`
	VerifyLiveness bool `json:"verify_liveness" yaml:"verify_liveness"`
}

// AutofixConfig controls automated patch generation and delivery guardrails.
type AutofixConfig struct {
	Enabled         bool     `json:"enabled" yaml:"enabled"`
	Mode            string   `json:"mode" yaml:"mode"`
	AllowedTypes    []string `json:"allowed_types" yaml:"allowed_types"`
	MaxChangedLines int      `json:"max_changed_lines" yaml:"max_changed_lines"`
	ProtectedPaths  []string `json:"protected_paths,omitempty" yaml:"protected_paths,omitempty"`
}

// AIReviewConfig controls LLM triage and code-minimization policy.
type AIReviewConfig struct {
	Enabled       bool   `json:"enabled" yaml:"enabled"`
	Provider      string `json:"provider" yaml:"provider"`
	SendCodeToLLM string `json:"send_code_to_llm" yaml:"send_code_to_llm"`
}

// AgentsConfig governs post-AI-agent hook behavior.
type AgentsConfig struct {
	PostAgentScan bool     `json:"post_agent_scan" yaml:"post_agent_scan"`
	BlockCommitOn []string `json:"block_commit_on" yaml:"block_commit_on"`
}

// IgnoreRule suppresses a specific rule across matching paths with required reason/expiry.
type IgnoreRule struct {
	Rule    string   `json:"rule" yaml:"rule"`
	Paths   []string `json:"paths,omitempty" yaml:"paths,omitempty"`
	Reason  string   `json:"reason" yaml:"reason"`
	Expires string   `json:"expires,omitempty" yaml:"expires,omitempty"`
}
