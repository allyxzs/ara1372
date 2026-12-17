package main

import "testing"

func TestDemoAudit(t *testing.T) {
	s, err := Audit(DemoRecords())
	if err != nil {
		t.Fatal(err)
	}
	if s.Metrics["records"] != 5 || s.Metrics["total_minutes"] != 120 || s.Metrics["at_risk"] != 3 {
		t.Fatalf("unexpected metrics: %v", s.Metrics)
	}
	if s.Metrics["mean_score"] != 63.0 {
		t.Fatalf("mean score = %v, want 63", s.Metrics["mean_score"])
	}
	if !s.Fictional {
		t.Fatal("demo must be labelled fictional")
	}
}

func TestAttentionFirstOrdering(t *testing.T) {
	s, _ := Audit(DemoRecords())
	if s.Items[0].Score != 30 || s.Items[len(s.Items)-1].Score != 100 {
		t.Fatalf("items not attention-first: %+v", s.Items)
	}
}

func TestScoreComponents(t *testing.T) {
	full := Record{ID: "x", Title: "t", LanguageLabel: "Example (fictional)", Consent: "granted", Checksum: true, BackupCopies: 3, RecordedYear: 2024}
	if score, flags := Score(full); score != 100 || len(flags) != 0 {
		t.Fatalf("full score = %d flags %v", score, flags)
	}
	bare := Record{ID: "y", Consent: "pending", AccessLevel: "restricted", BackupCopies: 1}
	score, flags := Score(bare)
	if score != 5 {
		t.Fatalf("bare score = %d, want 5", score)
	}
	for _, want := range []string{"missing_checksum", "single_copy", "consent_not_granted", "restricted_access"} {
		found := false
		for _, f := range flags {
			if f == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("missing flag %s in %v", want, flags)
		}
	}
}

func TestAuditRejectsEmptyAndDuplicates(t *testing.T) {
	if _, err := Audit(nil); err == nil {
		t.Fatal("empty audit must fail")
	}
	dup := []Record{{ID: "a"}, {ID: "a"}}
	if _, err := Audit(dup); err == nil {
		t.Fatal("duplicate ids must fail")
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() {
		t.Fatal("chart must be deterministic")
	}
}
