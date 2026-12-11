package policy

import "testing"

func TestInlineIgnoreParsingAndNonCriticalRestriction(t *testing.T) {
	ig, ok := ParseInlineIgnore(`x = eval(y)  # firmcode:ignore firmcode.py.assert-used reason=test assertion`)
	if !ok {
		t.Fatal("expected valid inline ignore")
	}
	if ig.RuleID != "firmcode.py.assert-used" || ig.Reason != "test assertion" {
		t.Fatalf("unexpected parsed ignore: %+v", ig)
	}

	if _, ok := ParseInlineIgnore(`# firmcode:ignore firmcode.py.sqli reason=   `); ok {
		t.Fatal("empty reason should be rejected")
	}

	gate := SeverityGate{
		BlockOn: []string{"critical", "high"},
		WarnOn:  []string{"medium"},
	}
	if CanInlineIgnore("critical", gate) || CanInlineIgnore("high", gate) {
		t.Fatal("inline ignore must never suppress block_on severities")
	}
	if !CanInlineIgnore("medium", gate) {
		t.Fatal("inline ignore should be allowed for warn_on medium severity")
	}
}
