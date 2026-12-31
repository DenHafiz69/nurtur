package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestGrowthLifecycleAndExports(t *testing.T) {
	env := newTestEnv(t)

	// Manual sheet lists Growth.
	res := env.do(t, http.MethodGet, "/manual/sheet", nil, true)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "/growth/sheet") {
		t.Fatalf("GET /manual/sheet = %d\n%s", res.Code, res.Body.String())
	}

	// Growth sheet renders metric and imperial.
	res = env.do(t, http.MethodGet, "/growth/sheet", nil, true)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "Weight (kg)") {
		t.Fatalf("GET /growth/sheet = %d", res.Code)
	}
	res = env.do(t, http.MethodGet, "/growth/sheet?unit=imperial", nil, true)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "Weight (lb)") {
		t.Fatalf("GET /growth/sheet?unit=imperial = %d", res.Code)
	}

	// Empty submission returns 422.
	res = env.do(t, http.MethodPost, "/growth", url.Values{
		"unit": {"metric"},
	}, true)
	if res.Code != http.StatusUnprocessableEntity {
		t.Fatalf("empty POST /growth = %d, want 422", res.Code)
	}

	// Create measurement.
	res = env.do(t, http.MethodPost, "/growth", url.Values{
		"unit":   {"metric"},
		"weight": {"4.25"},
		"height": {"54.5"},
		"head":   {"37.2"},
		"notes":  {"6-week checkup"},
	}, true)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "Growth logged.") {
		t.Fatalf("POST /growth = %d\n%s", res.Code, res.Body.String())
	}

	// Timeline shows the measurement.
	res = env.do(t, http.MethodGet, "/timeline", nil, false)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "4.25 kg · 54.5 cm · head 37.2 cm · 6-week checkup") {
		t.Fatalf("GET /timeline = %d\n%s", res.Code, res.Body.String())
	}

	// Edit sheet and update measurement.
	res = env.do(t, http.MethodGet, "/growth/1/sheet", nil, true)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `value="4.25"`) {
		t.Fatalf("GET /growth/1/sheet = %d", res.Code)
	}
	res = env.do(t, http.MethodPatch, "/growth/1", url.Values{
		"unit":   {"metric"},
		"weight": {"4.40"},
		"height": {"55.0"},
		"notes":  {"Updated checkup"},
	}, true)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "Growth updated.") {
		t.Fatalf("PATCH /growth/1 = %d\n%s", res.Code, res.Body.String())
	}

	// Delete & restore via timeline.
	res = env.do(t, http.MethodDelete, "/timeline/growth/1", nil, true)
	if res.Code != http.StatusOK {
		t.Fatalf("DELETE /timeline/growth/1 = %d", res.Code)
	}
	res = env.do(t, http.MethodPost, "/timeline/growth/1/restore", nil, true)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), "4.40 kg") {
		t.Fatalf("POST /timeline/growth/1/restore = %d\n%s", res.Code, res.Body.String())
	}

	// Exports include growth.
	for _, path := range []string{"/export.json", "/export.csv", "/export.sql"} {
		rec := env.do(t, http.MethodGet, path, nil, false)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "Updated checkup") {
			t.Fatalf("expected %s to include growth measurement", path)
		}
	}
}

func TestGrowthSaveFromNonDashboardViews(t *testing.T) {
	env := newTestEnv(t)

	// Growth sheets must target the always-present #toast-region so HTMX can
	// submit from /insights, /timeline, and other non-dashboard pages.
	res := env.do(t, http.MethodGet, "/growth/sheet", nil, true)
	if res.Code != http.StatusOK {
		t.Fatalf("GET /growth/sheet = %d", res.Code)
	}
	if !strings.Contains(res.Body.String(), `hx-target="#toast-region"`) {
		t.Fatalf("growth-sheet missing hx-target=#toast-region:\n%s", res.Body.String())
	}

	doHTMXFrom := func(method, path, currentURL string, form url.Values) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("HX-Request", "true")
		req.Header.Set("HX-Current-URL", currentURL)
		rec := httptest.NewRecorder()
		env.handler.ServeHTTP(rec, req)
		return rec
	}

	// Saving from /insights refreshes #insights-body and preserves query params.
	rec := doHTMXFrom(http.MethodPost, "/growth", "http://example.test/insights?range=14d&growth=height", url.Values{
		"unit":   {"metric"},
		"weight": {"5.10"},
		"height": {"58.5"},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /growth from /insights = %d\n%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("HX-Retarget"); got != "#insights-body" {
		t.Fatalf("POST /growth from /insights HX-Retarget = %q, want #insights-body", got)
	}
	if got := rec.Header().Get("HX-Trigger-After-Swap"); got != "sheet-saved" {
		t.Fatalf("POST /growth from /insights HX-Trigger-After-Swap = %q, want sheet-saved", got)
	}
	body := rec.Body.String()
	for _, want := range []string{`id="insights-body"`, "58.5 cm", "Growth logged."} {
		if !strings.Contains(body, want) {
			t.Fatalf("POST /growth from /insights missing %q:\n%s", want, body)
		}
	}

	// Edit sheet also targets #toast-region.
	res = env.do(t, http.MethodGet, "/growth/1/sheet", nil, true)
	if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), `hx-target="#toast-region"`) {
		t.Fatalf("GET /growth/1/sheet = %d, missing hx-target=#toast-region", res.Code)
	}

	// Updating from /timeline updates the row in place instead of retargeting #status-strip.
	rec = doHTMXFrom(http.MethodPatch, "/growth/1", "http://example.test/timeline", url.Values{
		"unit":   {"metric"},
		"weight": {"5.25"},
		"height": {"59.0"},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH /growth/1 from /timeline = %d\n%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("HX-Retarget"); got != "#row-growth-1" {
		t.Fatalf("PATCH /growth/1 from /timeline HX-Retarget = %q, want #row-growth-1", got)
	}
	if !strings.Contains(rec.Body.String(), "5.25 kg") {
		t.Fatalf("PATCH /growth/1 from /timeline missing updated weight:\n%s", rec.Body.String())
	}

	// Saving from another non-dashboard view (/settings) falls back to #toast-region.
	rec = doHTMXFrom(http.MethodPost, "/growth", "http://example.test/settings", url.Values{
		"unit":   {"metric"},
		"weight": {"5.30"},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /growth from /settings = %d\n%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("HX-Retarget"); got != "#toast-region" {
		t.Fatalf("POST /growth from /settings HX-Retarget = %q, want #toast-region", got)
	}
	if got := rec.Header().Get("HX-Trigger-After-Swap"); got != "sheet-saved" {
		t.Fatalf("POST /growth from /settings HX-Trigger-After-Swap = %q, want sheet-saved", got)
	}
	if strings.Contains(rec.Body.String(), `id="status-strip"`) {
		t.Fatalf("POST /growth from /settings should not emit status-strip:\n%s", rec.Body.String())
	}
}
