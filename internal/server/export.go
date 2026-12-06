package server

import (
	"archive/zip"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"nurtur/internal/album"
	"nurtur/internal/diaper"
	"nurtur/internal/feed"
	"nurtur/internal/sleep"
	"nurtur/internal/view"
)

func (s *Server) handleExportJSON(w http.ResponseWriter, r *http.Request) {
	feeds, diapers, sleeps, settings, err := s.exportData(r)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	now := s.clock.Now().UTC()

	type segmentJSON struct {
		ID        int64  `json:"id"`
		Side      string `json:"side"`
		StartedAt string `json:"started_at"`
		EndedAt   string `json:"ended_at,omitempty"`
	}
	type feedJSON struct {
		ID        int64         `json:"id"`
		StartedAt string        `json:"started_at"`
		EndedAt   string        `json:"ended_at,omitempty"`
		LastSide  string        `json:"last_side,omitempty"`
		Notes     string        `json:"notes,omitempty"`
		CreatedAt string        `json:"created_at"`
		DeletedAt string        `json:"deleted_at,omitempty"`
		Left      int64         `json:"left_minutes"`
		Right     int64         `json:"right_minutes"`
		Segments  []segmentJSON `json:"segments"`
	}
	type diaperJSON struct {
		ID          int64  `json:"id"`
		LoggedAt    string `json:"logged_at"`
		Type        string `json:"type"`
		Color       string `json:"color,omitempty"`
		Consistency string `json:"consistency,omitempty"`
		Notes       string `json:"notes,omitempty"`
		CreatedAt   string `json:"created_at"`
		DeletedAt   string `json:"deleted_at,omitempty"`
	}
	type sleepJSON struct {
		ID        int64  `json:"id"`
		StartedAt string `json:"started_at"`
		EndedAt   string `json:"ended_at,omitempty"`
		Notes     string `json:"notes,omitempty"`
		CreatedAt string `json:"created_at"`
		DeletedAt string `json:"deleted_at,omitempty"`
	}
	type albumJSON struct {
		ID            int64    `json:"id"`
		UploadID      string   `json:"upload_id"`
		TakenAt       string   `json:"taken_at"`
		TakenAtSource string   `json:"taken_at_source"`
		Caption       string   `json:"caption,omitempty"`
		Tag           string   `json:"tag,omitempty"`
		LocationName  string   `json:"location_name,omitempty"`
		LocationLat   *float64 `json:"location_lat,omitempty"`
		LocationLng   *float64 `json:"location_lng,omitempty"`
		Favorite      bool     `json:"favorite,omitempty"`
		Width         int      `json:"width"`
		Height        int      `json:"height"`
		Bytes         int64    `json:"bytes"`
		ThumbBytes    int64    `json:"thumb_bytes"`
		ContentType   string   `json:"content_type"`
		FullKey       string   `json:"full_key"`
		ThumbKey      string   `json:"thumb_key"`
		CreatedAt     string   `json:"created_at"`
		DeletedAt     string   `json:"deleted_at,omitempty"`
	}
	type bottleJSON struct {
		ID        int64  `json:"id"`
		LoggedAt  string `json:"logged_at"`
		MilkType  string `json:"milk_type"`
		AmountML  int    `json:"amount_ml"`
		Notes     string `json:"notes,omitempty"`
		CreatedAt string `json:"created_at"`
		DeletedAt string `json:"deleted_at,omitempty"`
	}
	type pumpJSON struct {
		ID              int64  `json:"id"`
		LoggedAt        string `json:"logged_at"`
		Side            string `json:"side"`
		AmountML        int    `json:"amount_ml"`
		DurationMinutes int    `json:"duration_minutes"`
		Notes           string `json:"notes,omitempty"`
		CreatedAt       string `json:"created_at"`
		DeletedAt       string `json:"deleted_at,omitempty"`
	}
	type solidJSON struct {
		ID        int64  `json:"id"`
		LoggedAt  string `json:"logged_at"`
		Food      string `json:"food"`
		Portion   string `json:"portion,omitempty"`
		Reaction  string `json:"reaction,omitempty"`
		Notes     string `json:"notes,omitempty"`
		CreatedAt string `json:"created_at"`
		DeletedAt string `json:"deleted_at,omitempty"`
	}
	type growthJSON struct {
		ID        int64  `json:"id"`
		LoggedAt  string `json:"logged_at"`
		WeightG   int    `json:"weight_g,omitempty"`
		HeightMM  int    `json:"height_mm,omitempty"`
		HeadMM    int    `json:"head_mm,omitempty"`
		Notes     string `json:"notes,omitempty"`
		CreatedAt string `json:"created_at"`
		DeletedAt string `json:"deleted_at,omitempty"`
	}
	type periodJSON struct {
		ID        int64  `json:"id"`
		StartDate string `json:"start_date"`
		EndDate   string `json:"end_date,omitempty"`
		Notes     string `json:"notes,omitempty"`
		CreatedAt string `json:"created_at"`
		DeletedAt string `json:"deleted_at,omitempty"`
	}

	albums, err := s.store.AllAlbumPhotos(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	bottles, err := s.store.AllBottles(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	pumps, err := s.store.AllPumps(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	solids, err := s.store.AllSolids(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	growths, err := s.store.AllGrowth(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	periods, err := s.store.AllPeriods(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	payload := struct {
		ExportedAt   string            `json:"exported_at"`
		Version      string            `json:"version"`
		BabyName     string            `json:"baby_name"`
		Timezone     string            `json:"timezone"`
		Feeds        []feedJSON        `json:"feeds"`
		Diapers      []diaperJSON      `json:"diapers"`
		Sleeps       []sleepJSON       `json:"sleeps"`
		Bottles      []bottleJSON      `json:"bottles"`
		Pumps        []pumpJSON        `json:"pumps"`
		Solids       []solidJSON       `json:"solids"`
		Growth       []growthJSON      `json:"growth"`
		Periods      []periodJSON      `json:"periods"`
		AlbumPhotos  []albumJSON       `json:"album_photos"`
		Settings     map[string]string `json:"settings"`
		PhotoStorage string            `json:"photo_storage"`
	}{
		ExportedAt:   now.Format(time.RFC3339),
		Version:      s.version,
		BabyName:     s.currentBabyName(r.Context()),
		Timezone:     s.loc.String(),
		Settings:     settings,
		PhotoStorage: "external; this export has album metadata and object keys, not photo bytes",
	}

	for _, f := range feeds {
		left, right := f.Totals(now)
		item := feedJSON{
			ID:        f.ID,
			StartedAt: view.ISO(f.StartedAt),
			EndedAt:   isoPtr(f.EndedAt),
			LastSide:  string(f.LastSide),
			Notes:     f.Notes,
			CreatedAt: view.ISO(f.CreatedAt),
			DeletedAt: isoPtr(f.DeletedAt),
			Left:      int64(left / time.Minute),
			Right:     int64(right / time.Minute),
		}
		for _, seg := range f.Segments {
			item.Segments = append(item.Segments, segmentJSON{
				ID:        seg.ID,
				Side:      string(seg.Side),
				StartedAt: view.ISO(seg.StartedAt),
				EndedAt:   isoPtr(seg.EndedAt),
			})
		}
		payload.Feeds = append(payload.Feeds, item)
	}
	for _, d := range diapers {
		payload.Diapers = append(payload.Diapers, diaperJSON{
			ID:          d.ID,
			LoggedAt:    view.ISO(d.LoggedAt),
			Type:        string(d.Kind),
			Color:       string(d.Color),
			Consistency: string(d.Consistency),
			Notes:       d.Notes,
			CreatedAt:   view.ISO(d.CreatedAt),
			DeletedAt:   isoPtr(d.DeletedAt),
		})
	}
	for _, session := range sleeps {
		payload.Sleeps = append(payload.Sleeps, sleepJSON{
			ID:        session.ID,
			StartedAt: view.ISO(session.StartedAt),
			EndedAt:   isoPtr(session.EndedAt),
			Notes:     session.Notes,
			CreatedAt: view.ISO(session.CreatedAt),
			DeletedAt: isoPtr(session.DeletedAt),
		})
	}
	for _, photo := range albums {
		payload.AlbumPhotos = append(payload.AlbumPhotos, albumJSON{
			ID:            photo.ID,
			UploadID:      photo.UploadID,
			TakenAt:       view.ISO(photo.TakenAt),
			TakenAtSource: string(photo.TakenAtSource),
			Caption:       photo.Caption,
			Tag:           photo.Tag,
			LocationName:  photo.LocationName,
			LocationLat:   photo.LocationLat,
			LocationLng:   photo.LocationLng,
			Favorite:      photo.Favorite,
			Width:         photo.Width,
			Height:        photo.Height,
			Bytes:         photo.Bytes,
			ThumbBytes:    photo.ThumbBytes,
			ContentType:   photo.ContentType,
			FullKey:       photo.FullKey,
			ThumbKey:      photo.ThumbKey,
			CreatedAt:     view.ISO(photo.CreatedAt),
			DeletedAt:     isoPtr(photo.DeletedAt),
		})
	}
	for _, b := range bottles {
		payload.Bottles = append(payload.Bottles, bottleJSON{
			ID:        b.ID,
			LoggedAt:  view.ISO(b.LoggedAt),
			MilkType:  string(b.MilkType),
			AmountML:  b.AmountML,
			Notes:     b.Notes,
			CreatedAt: view.ISO(b.CreatedAt),
			DeletedAt: isoPtr(b.DeletedAt),
		})
	}
	for _, p := range pumps {
		payload.Pumps = append(payload.Pumps, pumpJSON{
			ID:              p.ID,
			LoggedAt:        view.ISO(p.LoggedAt),
			Side:            string(p.Side),
			AmountML:        p.AmountML,
			DurationMinutes: p.DurationMinutes,
			Notes:           p.Notes,
			CreatedAt:       view.ISO(p.CreatedAt),
			DeletedAt:       isoPtr(p.DeletedAt),
		})
	}
	for _, sol := range solids {
		payload.Solids = append(payload.Solids, solidJSON{
			ID:        sol.ID,
			LoggedAt:  view.ISO(sol.LoggedAt),
			Food:      sol.Food,
			Portion:   string(sol.Portion),
			Reaction:  string(sol.Reaction),
			Notes:     sol.Notes,
			CreatedAt: view.ISO(sol.CreatedAt),
			DeletedAt: isoPtr(sol.DeletedAt),
		})
	}
	for _, g := range growths {
		payload.Growth = append(payload.Growth, growthJSON{
			ID:        g.ID,
			LoggedAt:  view.ISO(g.LoggedAt),
			WeightG:   g.WeightG,
			HeightMM:  g.HeightMM,
			HeadMM:    g.HeadMM,
			Notes:     g.Notes,
			CreatedAt: view.ISO(g.CreatedAt),
			DeletedAt: isoPtr(g.DeletedAt),
		})
	}
	for _, p := range periods {
		payload.Periods = append(payload.Periods, periodJSON{
			ID:        p.ID,
			StartDate: p.StartDate,
			EndDate:   p.EndDate,
			Notes:     p.Notes,
			CreatedAt: view.ISO(p.CreatedAt),
			DeletedAt: isoPtr(p.DeletedAt),
		})
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="nurtur-%s.json"`, now.In(s.loc).Format("2006-01-02")))
	w.Header().Set("Cache-Control", "no-store")
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	_ = encoder.Encode(payload)
}

func (s *Server) handleExportCSV(w http.ResponseWriter, r *http.Request) {
	feeds, diapers, sleeps, _, err := s.exportData(r)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	now := s.clock.Now().UTC()

	bottles, err := s.store.AllBottles(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	pumps, err := s.store.AllPumps(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	solids, err := s.store.AllSolids(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	growths, err := s.store.AllGrowth(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="nurtur-%s.csv"`, now.In(s.loc).Format("2006-01-02")))
	w.Header().Set("Cache-Control", "no-store")

	out := csv.NewWriter(w)
	_ = out.Write([]string{
		"kind", "id", "started_at", "ended_at", "left_minutes", "right_minutes",
		"last_side", "type", "color", "consistency", "notes", "created_at", "deleted_at",
		"amount_ml", "duration_minutes", "food", "portion", "reaction",
		"weight_g", "height_mm", "head_mm",
	})

	for _, f := range feeds {
		left, right := f.Totals(now)
		_ = out.Write([]string{
			"feed", strconv.FormatInt(f.ID, 10), view.ISO(f.StartedAt), isoPtr(f.EndedAt),
			strconv.FormatInt(int64(left/time.Minute), 10), strconv.FormatInt(int64(right/time.Minute), 10),
			string(f.LastSide), "", "", "", f.Notes, view.ISO(f.CreatedAt), isoPtr(f.DeletedAt),
			"", "", "", "", "", "", "", "",
		})
	}
	for _, d := range diapers {
		_ = out.Write([]string{
			"diaper", strconv.FormatInt(d.ID, 10), view.ISO(d.LoggedAt), "",
			"", "", "", string(d.Kind), string(d.Color), string(d.Consistency), d.Notes,
			view.ISO(d.CreatedAt), isoPtr(d.DeletedAt),
			"", "", "", "", "", "", "", "",
		})
	}
	for _, session := range sleeps {
		_ = out.Write([]string{
			"sleep", strconv.FormatInt(session.ID, 10), view.ISO(session.StartedAt), isoPtr(session.EndedAt),
			"", "", "", "", "", "", session.Notes, view.ISO(session.CreatedAt), isoPtr(session.DeletedAt),
			"", "", "", "", "", "", "", "",
		})
	}
	for _, bt := range bottles {
		_ = out.Write([]string{
			"bottle", strconv.FormatInt(bt.ID, 10), view.ISO(bt.LoggedAt), "",
			"", "", "", string(bt.MilkType), "", "", bt.Notes, view.ISO(bt.CreatedAt), isoPtr(bt.DeletedAt),
			strconv.Itoa(bt.AmountML), "", "", "", "", "", "", "",
		})
	}
	for _, p := range pumps {
		_ = out.Write([]string{
			"pump", strconv.FormatInt(p.ID, 10), view.ISO(p.LoggedAt), "",
			"", "", string(p.Side), "", "", "", p.Notes, view.ISO(p.CreatedAt), isoPtr(p.DeletedAt),
			strconv.Itoa(p.AmountML), strconv.Itoa(p.DurationMinutes), "", "", "", "", "", "",
		})
	}
	for _, sol := range solids {
		_ = out.Write([]string{
			"solid", strconv.FormatInt(sol.ID, 10), view.ISO(sol.LoggedAt), "",
			"", "", "", "", "", "", sol.Notes, view.ISO(sol.CreatedAt), isoPtr(sol.DeletedAt),
			"", "", sol.Food, string(sol.Portion), string(sol.Reaction), "", "", "",
		})
	}
	for _, g := range growths {
		_ = out.Write([]string{
			"growth", strconv.FormatInt(g.ID, 10), view.ISO(g.LoggedAt), "",
			"", "", "", "", "", "", g.Notes, view.ISO(g.CreatedAt), isoPtr(g.DeletedAt),
			"", "", "", "", "",
			strconv.Itoa(g.WeightG), strconv.Itoa(g.HeightMM), strconv.Itoa(g.HeadMM),
		})
	}
	out.Flush()
}

func (s *Server) handleExportSQL(w http.ResponseWriter, r *http.Request) {
	feeds, diapers, sleeps, settings, err := s.exportData(r)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	albums, err := s.store.AllAlbumPhotos(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	bottles, err := s.store.AllBottles(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	pumps, err := s.store.AllPumps(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	solids, err := s.store.AllSolids(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	now := s.clock.Now().UTC()

	w.Header().Set("Content-Type", "application/sql; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="nurtur-%s.sql"`, now.In(s.loc).Format("2006-01-02")))
	w.Header().Set("Cache-Control", "no-store")

	var b strings.Builder
	b.WriteString("-- Nurtur logical export. Replay into a fresh Turso/SQLite database.\n")
	b.WriteString("-- This export contains one account's data, written to the account 0 namespace.\n")
	fmt.Fprintf(&b, "-- Exported %s (version %s, timezone %s)\n\n", now.Format(time.RFC3339), s.version, s.loc.String())
	b.WriteString("BEGIN TRANSACTION;\n\n")
	b.WriteString("CREATE TABLE IF NOT EXISTS schema_migrations (\n    version    TEXT PRIMARY KEY,\n    applied_at TEXT NOT NULL\n);\n\n")

	if s.migrations != nil {
		if err := writeSchema(&b, s.migrations); err != nil {
			s.serverError(w, r, err)
			return
		}
	}

	for _, f := range feeds {
		fmt.Fprintf(&b, "INSERT INTO feeds (id, account_id, started_at, ended_at, last_side, notes, created_at, deleted_at) VALUES (%d, 0, %s, %s, %s, %s, %s, %s);\n",
			f.ID, sqlText(view.ISO(f.StartedAt)), sqlTimePtr(f.EndedAt), sqlNullable(string(f.LastSide)),
			sqlNullable(f.Notes), sqlText(view.ISO(f.CreatedAt)), sqlTimePtr(f.DeletedAt))
		for _, seg := range f.Segments {
			fmt.Fprintf(&b, "INSERT INTO feed_segments (id, account_id, feed_id, side, started_at, ended_at) VALUES (%d, 0, %d, %s, %s, %s);\n",
				seg.ID, seg.FeedID, sqlText(string(seg.Side)), sqlText(view.ISO(seg.StartedAt)), sqlTimePtr(seg.EndedAt))
		}
	}
	for _, d := range diapers {
		fmt.Fprintf(&b, "INSERT INTO diapers (id, account_id, logged_at, type, color, consistency, notes, created_at, deleted_at) VALUES (%d, 0, %s, %s, %s, %s, %s, %s, %s);\n",
			d.ID, sqlText(view.ISO(d.LoggedAt)), sqlText(string(d.Kind)), sqlNullable(string(d.Color)),
			sqlNullable(string(d.Consistency)), sqlNullable(d.Notes), sqlText(view.ISO(d.CreatedAt)), sqlTimePtr(d.DeletedAt))
	}
	for _, session := range sleeps {
		fmt.Fprintf(&b, "INSERT INTO sleeps (id, account_id, started_at, ended_at, notes, created_at, deleted_at) VALUES (%d, 0, %s, %s, %s, %s, %s);\n",
			session.ID, sqlText(view.ISO(session.StartedAt)), sqlTimePtr(session.EndedAt),
			sqlNullable(session.Notes), sqlText(view.ISO(session.CreatedAt)), sqlTimePtr(session.DeletedAt))
	}
	for _, bt := range bottles {
		fmt.Fprintf(&b, "INSERT INTO bottles (id, account_id, logged_at, milk_type, amount_ml, notes, created_at, deleted_at) VALUES (%d, 0, %s, %s, %d, %s, %s, %s);\n",
			bt.ID, sqlText(view.ISO(bt.LoggedAt)), sqlText(string(bt.MilkType)), bt.AmountML,
			sqlNullable(bt.Notes), sqlText(view.ISO(bt.CreatedAt)), sqlTimePtr(bt.DeletedAt))
	}
	for _, p := range pumps {
		fmt.Fprintf(&b, "INSERT INTO pumps (id, account_id, logged_at, side, amount_ml, duration_minutes, notes, created_at, deleted_at) VALUES (%d, 0, %s, %s, %d, %d, %s, %s, %s);\n",
			p.ID, sqlText(view.ISO(p.LoggedAt)), sqlText(string(p.Side)), p.AmountML, p.DurationMinutes,
			sqlNullable(p.Notes), sqlText(view.ISO(p.CreatedAt)), sqlTimePtr(p.DeletedAt))
	}
	for _, sol := range solids {
		fmt.Fprintf(&b, "INSERT INTO solids (id, account_id, logged_at, food, portion, reaction, notes, created_at, deleted_at) VALUES (%d, 0, %s, %s, %s, %s, %s, %s, %s);\n",
			sol.ID, sqlText(view.ISO(sol.LoggedAt)), sqlText(sol.Food), sqlText(string(sol.Portion)),
			sqlText(string(sol.Reaction)), sqlNullable(sol.Notes), sqlText(view.ISO(sol.CreatedAt)), sqlTimePtr(sol.DeletedAt))
	}
	for _, photo := range albums {
		fav := 0
		if photo.Favorite {
			fav = 1
		}
		fmt.Fprintf(&b, "INSERT INTO album_photos (id, account_id, upload_id, taken_at, taken_at_source, caption, tag, location_name, location_lat, location_lng, favorite, width, height, bytes, thumb_bytes, content_type, full_key, thumb_key, created_at, deleted_at) VALUES (%d, 0, %s, %s, %s, %s, %s, %s, %s, %s, %d, %d, %d, %d, %d, %s, %s, %s, %s, %s);\n",
			photo.ID, sqlText(photo.UploadID), sqlText(view.ISO(photo.TakenAt)), sqlText(string(photo.TakenAtSource)),
			sqlNullable(photo.Caption), sqlText(photo.Tag), sqlText(photo.LocationName), sqlFloatPtr(photo.LocationLat), sqlFloatPtr(photo.LocationLng), fav,
			photo.Width, photo.Height, photo.Bytes, photo.ThumbBytes,
			sqlText(photo.ContentType), sqlText(photo.FullKey), sqlText(photo.ThumbKey),
			sqlText(view.ISO(photo.CreatedAt)), sqlTimePtr(photo.DeletedAt))
	}
	keys := make([]string, 0, len(settings))
	for key := range settings {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		fmt.Fprintf(&b, "INSERT INTO settings (account_id, key, value) VALUES (0, %s, %s);\n", sqlText(key), sqlText(settings[key]))
	}

	// Mark migrations as applied so the app does not try to recreate tables.
	if s.migrations != nil {
		versions, err := migrationVersions(s.migrations)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		for _, version := range versions {
			fmt.Fprintf(&b, "INSERT OR IGNORE INTO schema_migrations (version, applied_at) VALUES (%s, %s);\n",
				sqlText(version), sqlText(now.Format(time.RFC3339)))
		}
	}

	if growths, err := s.store.AllGrowth(r.Context()); err == nil {
		for _, g := range growths {
			fmt.Fprintf(&b,
				"INSERT INTO growth (id, logged_at, weight_g, height_mm, head_mm, notes, created_at, deleted_at) VALUES (%d, %s, %d, %d, %d, %s, %s, %s);\n",
				g.ID, sqlText(view.ISO(g.LoggedAt)), g.WeightG, g.HeightMM, g.HeadMM, sqlNullable(g.Notes), sqlText(view.ISO(g.CreatedAt)), sqlTimePtr(g.DeletedAt),
			)
		}
	}
	if periods, err := s.store.AllPeriods(r.Context()); err == nil {
		for _, p := range periods {
			fmt.Fprintf(&b,
				"INSERT INTO periods (id, account_id, start_date, end_date, notes, created_at, deleted_at) VALUES (%d, 0, %s, %s, %s, %s, %s);\n",
				p.ID, sqlText(p.StartDate), sqlNullable(p.EndDate), sqlNullable(p.Notes), sqlText(view.ISO(p.CreatedAt)), sqlTimePtr(p.DeletedAt),
			)
		}
	}

	b.WriteString("\nCOMMIT;\n")
	_, _ = io.WriteString(w, b.String())
}

func (s *Server) exportData(r *http.Request) ([]feed.Feed, []diaper.Diaper, []sleep.Session, map[string]string, error) {
	ctx := r.Context()
	feeds, err := s.store.AllFeeds(ctx)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	diapers, err := s.store.AllDiapers(ctx)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	sleeps, err := s.store.AllSleeps(ctx)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	settings, err := s.store.Settings(ctx)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	return feeds, diapers, sleeps, settings, nil
}

func writeSchema(b *strings.Builder, migrations fs.FS) error {
	entries, err := fs.ReadDir(migrations, ".")
	if err != nil {
		return fmt.Errorf("server: read migrations for export: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	for _, name := range names {
		body, err := fs.ReadFile(migrations, name)
		if err != nil {
			return fmt.Errorf("server: read migration %s: %w", name, err)
		}
		b.WriteString("-- " + name + "\n")
		b.Write(body)
		b.WriteString("\n\n")
	}
	return nil
}

func migrationVersions(migrations fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(migrations, ".")
	if err != nil {
		return nil, fmt.Errorf("server: read migrations: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

func isoPtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return view.ISO(*t)
}

func sqlText(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func sqlNullable(value string) string {
	if value == "" {
		return "NULL"
	}
	return sqlText(value)
}

func sqlTimePtr(t *time.Time) string {
	if t == nil {
		return "NULL"
	}
	return sqlText(view.ISO(*t))
}

func sqlFloatPtr(v *float64) string {
	if v == nil {
		return "NULL"
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}

const (
	// maxPhotoZipBytes keeps each downloaded photo archive strictly under 100 MB.
	maxPhotoZipBytes = 100 * 1000 * 1000
	zipEOCDOverhead  = 22
	zipEntryOverhead = 128
)

type photoZipEntry struct {
	photo    album.Photo
	filename string
}

type photoZipPart struct {
	partNumber     int
	entries        []photoZipEntry
	estimatedBytes int64
}

func partitionPhotoZipParts(photos []album.Photo, loc *time.Location, maxBytes int64) []photoZipPart {
	if maxBytes <= 0 {
		maxBytes = maxPhotoZipBytes
	}
	if loc == nil {
		loc = time.UTC
	}

	var parts []photoZipPart
	current := photoZipPart{
		partNumber:     1,
		estimatedBytes: zipEOCDOverhead,
	}

	for _, p := range photos {
		if p.DeletedAt != nil {
			continue
		}
		filename := fmt.Sprintf("nurtur-%s-%d.%s", p.TakenAt.In(loc).Format("2006-01-02-1504"), p.ID, albumFileExtension(p.ContentType))
		size := max(p.Bytes, 0)
		entryBytes := size + zipEntryOverhead + int64(2*len(filename))

		if len(current.entries) > 0 && current.estimatedBytes+entryBytes > maxBytes {
			parts = append(parts, current)
			current = photoZipPart{
				partNumber:     len(parts) + 1,
				estimatedBytes: zipEOCDOverhead,
			}
		}
		current.entries = append(current.entries, photoZipEntry{
			photo:    p,
			filename: filename,
		})
		current.estimatedBytes += entryBytes
	}

	if len(current.entries) > 0 {
		parts = append(parts, current)
	}
	return parts
}

func (s *Server) handleExportPhotosZip(w http.ResponseWriter, r *http.Request) {
	if s.album == nil {
		s.serverError(w, r, fmt.Errorf("server: album storage is not configured"))
		return
	}
	photos, err := s.store.AllAlbumPhotos(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	parts := partitionPhotoZipParts(photos, s.loc, maxPhotoZipBytes)
	dateStr := s.clock.Now().In(s.loc).Format("2006-01-02")

	rawPart := strings.TrimSpace(r.URL.Query().Get("part"))
	if len(parts) == 0 {
		if rawPart != "" && rawPart != "1" {
			s.notFound(w)
			return
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="nurtur-photos-%s.zip"`, dateStr))
		w.Header().Set("Cache-Control", "no-store")
		zw := zip.NewWriter(w)
		_ = zw.Close()
		return
	}

	partNum := 1
	if rawPart != "" {
		parsed, err := strconv.Atoi(rawPart)
		if err != nil || parsed < 1 || parsed > len(parts) {
			s.notFound(w)
			return
		}
		partNum = parsed
	}

	selected := parts[partNum-1]
	zipName := fmt.Sprintf("nurtur-photos-%s.zip", dateStr)
	if len(parts) > 1 {
		zipName = fmt.Sprintf("nurtur-photos-%s-part-%d-of-%d.zip", dateStr, partNum, len(parts))
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, zipName))
	w.Header().Set("Cache-Control", "no-store")

	zw := zip.NewWriter(w)
	for _, entry := range selected.entries {
		body, _, err := s.album.Get(r.Context(), entry.photo.FullKey)
		if err != nil {
			if !errors.Is(err, album.ErrNotFound) && s.log != nil {
				s.log.Warn("export photos zip: read object failed", "photo_id", entry.photo.ID, "err", err)
			}
			continue
		}
		hdr := &zip.FileHeader{
			Name:     entry.filename,
			Method:   zip.Store,
			Modified: entry.photo.TakenAt.In(s.loc),
		}
		fw, err := zw.CreateHeader(hdr)
		if err != nil {
			_ = body.Close()
			break
		}
		_, copyErr := io.Copy(fw, body)
		_ = body.Close()
		if copyErr != nil {
			break
		}
	}
	_ = zw.Close()
}
