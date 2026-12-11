package finding

import "testing"

func TestComputeFingerprintStableAcrossWhitespaceAndLines(t *testing.T) {
	fp1 := ComputeFingerprint("firmcode.py.sqli", "  cursor.execute( f'SELECT {x}' ) ", "get_user")
	fp2 := ComputeFingerprint("firmcode.py.sqli", "cursor.execute(\n\tf'SELECT {x}'\n)", "get_user")
	if fp1 != fp2 {
		t.Fatalf("fingerprints differed: %s vs %s", fp1, fp2)
	}
	if len(fp1) != 19 || fp1[:3] != "fp_" {
		t.Fatalf("unexpected fingerprint format: %q", fp1)
	}
}

func TestIsBlockingRespectsBaseAndGate(t *testing.T) {
	baseHigh := Finding{Severity: SeverityHigh, IntroducedIn: "base"}
	headHigh := Finding{Severity: SeverityHigh, IntroducedIn: "head"}
	headMed := Finding{Severity: SeverityMedium, IntroducedIn: "head"}

	blockOn := []string{"critical", "high"}
	if IsBlocking(baseHigh, blockOn, true) {
		t.Fatal("base-branch finding should not block when onlyNew=true")
	}
	if !IsBlocking(headHigh, blockOn, true) {
		t.Fatal("new head high finding should block")
	}
	if IsBlocking(headMed, blockOn, true) {
		t.Fatal("medium finding should not block when block_on=[critical, high]")
	}
}
