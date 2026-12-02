package period

import "testing"

func TestValidateAndDuration(t *testing.T) {
	today := "2026-12-02"

	valid := Period{StartDate: "2026-11-28", EndDate: "2026-12-02"}
	if err := valid.Validate(today); err != nil {
		t.Fatalf("expected valid period, got %v", err)
	}
	if got := valid.DurationDays(today); got != 5 {
		t.Fatalf("DurationDays = %d, want 5", got)
	}
	if !valid.ContainsDate("2026-11-30", today) || valid.ContainsDate("2026-11-27", today) {
		t.Fatalf("unexpected ContainsDate result")
	}

	ongoing := Period{StartDate: "2026-11-30"}
	if err := ongoing.Validate(today); err != nil {
		t.Fatalf("expected valid ongoing period, got %v", err)
	}
	if got := ongoing.DurationDays(today); got != 3 {
		t.Fatalf("ongoing DurationDays = %d, want 3", got)
	}

	if err := (Period{StartDate: "2026-12-05"}).Validate(today); err == nil {
		t.Fatalf("expected error for future start date")
	}
	if err := (Period{StartDate: "2026-12-02", EndDate: "2026-12-01"}).Validate(today); err == nil {
		t.Fatalf("expected error when end_date < start_date")
	}
}

func TestOverlaps(t *testing.T) {
	today := "2026-12-02"
	a := Period{StartDate: "2026-11-01", EndDate: "2026-11-05"}
	b := Period{StartDate: "2026-11-05", EndDate: "2026-11-09"}
	c := Period{StartDate: "2026-11-06", EndDate: "2026-11-10"}
	if !Overlaps(a, b, today) {
		t.Fatalf("expected touching boundary dates to overlap")
	}
	if Overlaps(a, c, today) {
		t.Fatalf("expected disjoint periods not to overlap")
	}
}
