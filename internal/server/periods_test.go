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

	// Log a bottle today so the Milk chart renders with period-day highlight.
	if _, _, err := env.store.CreateBottle(ctx, intake.MilkBreast, 120, now.Add(-1*time.Hour), now, "", false); err != nil {
		t.Fatalf("create bottle: %v", err)
	}

	// Trends shows Cycle card, avg cycle, active status, AND period-day highlight on milk chart.
	res = env.do(t, http.MethodGet, "/insights", nil, false)
	body := res.Body.String()
	if res.Code != http.StatusOK {
		t.Fatalf("GET /insights = %d", res.Code)
	}
	for _, want := range []string{
		"Cycle &amp; period",
		"Day 2",
		"29 days",
		"End today",
		"chart-period-bg",
		"Period day",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("GET /insights missing %q", want)
		}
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
