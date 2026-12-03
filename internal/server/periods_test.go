package server

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"nurtur/internal/intake"
)

func TestPeriodTrackingLifecycleAndInsightsOverlay(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	now := env.clock.Now().UTC()
	today := now.Format("2006-01-02")
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	lastMonthStart := now.AddDate(0, 0, -30).Format("2006-01-02")
	lastMonthEnd := now.AddDate(0, 0, -26).Format("2006-01-02")

	// Off by default: Trends does not show Cycle card, manual sheet hides Period.
	res := env.do(t, http.MethodGet, "/insights", nil, false)
	if res.Code != http.StatusOK || strings.Contains(res.Body.String(), "Cycle &amp; period") {
		t.Fatalf("expected period card hidden by default, status=%d", res.Code)
	}
	res = env.do(t, http.MethodGet, "/manual/sheet", nil, true)
	if res.Code != http.StatusOK || strings.Contains(res.Body.String(), "/periods/sheet") {
		t.Fatalf("expected period hidden in manual sheet by default")
	}

	// Enable Period tracking in Settings -> Trackers.
	res = env.do(t, http.MethodPost, "/settings/trackers", url.Values{
		"feeding_mode":  {"hybrid"},
		"volume_unit":   {"ml"},
		"track_periods": {"1"},
	}, true)
	if res.Code != http.StatusOK {
		t.Fatalf("save trackers = %d: %s", res.Code, res.Body.String())
	}

	// Log a completed past period and start an active one yesterday.
	res = env.do(t, http.MethodPost, "/periods", url.Values{
		"start_date": {lastMonthStart},
		"end_date":   {lastMonthEnd},
	}, true)
	if res.Code != http.StatusOK {
		t.Fatalf("create past period = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/periods", url.Values{
		"start_date": {yesterday},
	}, true)
	if res.Code != http.StatusOK {
		t.Fatalf("create active period = %d: %s", res.Code, res.Body.String())
	}

	// Log a bottle and pump today so charts render with period-day highlight.
	if _, _, err := env.store.CreateBottle(ctx, intake.MilkBreast, 120, now.Add(-1*time.Hour), now, "", false); err != nil {
		t.Fatalf("create bottle: %v", err)
	}
	if _, err := env.store.CreatePump(ctx, intake.SideBoth, 100, 15, now.Add(-2*time.Hour), now, ""); err != nil {
		t.Fatalf("create pump: %v", err)
	}

	// Default Trends (Baby's View) shows baby cards and view switcher, not Cycle card.
	res = env.do(t, http.MethodGet, "/insights", nil, false)
	body := res.Body.String()
	if res.Code != http.StatusOK {
		t.Fatalf("GET /insights = %d", res.Code)
	}
	if strings.Contains(body, "Cycle &amp; period") {
		t.Fatalf("expected Cycle & period card only in Mother's View")
	}
	if !strings.Contains(body, "view=mother") || !strings.Contains(body, "chart-period-bg") {
		t.Errorf("GET /insights missing Mother switcher or milk chart period highlight")
	}

	// Mother's View shows Cycle card, avg cycle, active status, AND Pumping & supply with period-day highlight.
	res = env.do(t, http.MethodGet, "/insights?view=mother", nil, false)
	mBody := res.Body.String()
	if res.Code != http.StatusOK {
		t.Fatalf("GET /insights?view=mother = %d", res.Code)
	}
	for _, want := range []string{
		"Cycle &amp; period",
		"Day 2",
		"29 days",
		"End today",
		"Pumping &amp; supply",
		"chart-period-bg",
		"Period day",
		"cycle-cal-grid",
		"Fertile",
		"Ovulation",
	} {
		if !strings.Contains(mBody, want) {
			t.Errorf("GET /insights?view=mother missing %q", want)
		}
	}
	if strings.Contains(mBody, "Checkup snapshot") {
		t.Errorf("Mother's View should not include baby Checkup snapshot")
	}

	// Month navigation works via partial.
	nextMonth := now.AddDate(0, 1, 0).Format("2006-01")
	res = env.do(t, http.MethodGet, "/insights/partial?view=mother&month="+nextMonth, nil, true)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "cycle-cal-grid") {
		t.Fatalf("GET /insights/partial month nav = %d", res.Code)
	}

	// Periods do NOT appear in baby's /timeline.
	res = env.do(t, http.MethodGet, "/timeline", nil, false)
	if res.Code != http.StatusOK || strings.Contains(res.Body.String(), "Period") {
		t.Fatalf("periods should not appear in /timeline")
	}

	// End the active period today.
	res = env.do(t, http.MethodPost, "/periods/2/end", url.Values{
		"end_date": {today},
	}, true)
	if res.Code != http.StatusOK {
		t.Fatalf("end period = %d: %s", res.Code, res.Body.String())
	}

	// JSON and SQL exports include periods.
	res = env.do(t, http.MethodGet, "/export.json", nil, false)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `"periods"`) {
		t.Fatalf("export.json missing periods")
	}
	res = env.do(t, http.MethodGet, "/export.sql", nil, false)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "INSERT INTO periods") {
		t.Fatalf("export.sql missing INSERT INTO periods")
	}
}
