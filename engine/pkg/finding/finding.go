// Package finding defines Guardline's SARIF-compatible normalized finding model.
package finding

// Severity represents finding criticality aligned with policy gates.
type Severity string

const (
	SeverityCritical Severity = "critical"
	SeverityHigh     Severity = "high"
	SeverityMedium   Severity = "medium"
	SeverityLow      Severity = "low"
	SeverityInfo     Severity = "info"
)

// Confidence indicates detector or fix-verification confidence.
type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"
)

// Location identifies a contiguous code span in a repository file.
type Location struct {
	Path      string `json:"path"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
}

// Evidence captures source/sink context for taint or rule findings.
type Evidence struct {
	Source string `json:"source,omitempty"`
	Sink   string `json:"sink,omitempty"`
}

// Triage records automated or human verdict metadata for a finding.
type Triage struct {
	Verdict   string `json:"verdict"`
	Reasoning string `json:"reasoning,omitempty"`
	By        string `json:"by"`
}

// Finding represents a single normalized security or quality finding.
type Finding struct {
	ID           string     `json:"id"`
	Fingerprint  string     `json:"fingerprint"`
	RuleID       string     `json:"rule_id"`
	Tool         string     `json:"tool"`
	Severity     Severity   `json:"severity"`
	Confidence   Confidence `json:"confidence"`
	Category     string     `json:"category"`
	CWE          []string   `json:"cwe,omitempty"`
	Location     Location   `json:"location"`
	CodeFlows    []Location `json:"code_flows,omitempty"`
	Message      string     `json:"message"`
	Evidence     *Evidence  `json:"evidence,omitempty"`
	FixAvailable bool       `json:"fix_available"`
	IntroducedIn string     `json:"introduced_in,omitempty"`
	Triage       *Triage    `json:"triage,omitempty"`
}
