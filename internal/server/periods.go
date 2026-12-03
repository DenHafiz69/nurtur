package server

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"nurtur/internal/period"
	"nurtur/internal/view"
)

func (s *Server) handlePeriodSheet(w http.ResponseWriter, r *http.Request) {
	data, err := s.buildPage(r.Context(), nonceFrom(r.Context()), nil)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	today := s.todayISO()
	data.PeriodSheet = &view.PeriodSheetView{
		StartDate: today,
		MaxDate:   today,
	}
	s.renderSheet(w, r, "period-sheet", data)
}

func (s *Server) handleCreatePeriod(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, "Couldn't read that form. Try again.")
		return
	}
	today := s.todayISO()
	now := s.clock.Now().UTC()

	startDate := strings.TrimSpace(r.FormValue("start_date"))
	if startDate == "" {
		startDate = today
	}
	endDate := strings.TrimSpace(r.FormValue("end_date"))
	notes := strings.TrimSpace(r.FormValue("notes"))

	p, err := s.store.CreatePeriod(r.Context(), period.Period{
		StartDate: startDate,
		EndDate:   endDate,
		Notes:     notes,
	}, today, now)
	if err != nil {
		if msg, field, ok := periodFormError(err); ok {
			s.respondPeriodSheetError(w, r, startDate, endDate, notes, today, msg, field)
			return
		}
		s.serverError(w, r, err)
		return
	}

	msg := "Period logged."
	if p.Active() {
		msg = "Period started."
	}
	s.respondPeriodMutation(w, r, &view.Toast{
		Kind:         "success",
		Message:      msg,
		ActionLabel:  "Edit",
		ActionURL:    fmt.Sprintf("/periods/%d/sheet", p.ID),
		ActionMethod: "get",
		ActionTarget: "#action-dialog",
	})
}

func (s *Server) handleEndPeriod(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		s.notFound(w)
		return
	}
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, "Couldn't read that form. Try again.")
		return
	}
	today := s.todayISO()
	endDate := strings.TrimSpace(r.FormValue("end_date"))
	if endDate == "" {
		endDate = today
	}
	p, err := s.store.EndPeriod(r.Context(), id, endDate, today)
	if errors.Is(err, period.ErrNotFound) {
		s.notFound(w)
		return
	}
	if err != nil {
		if msg, _, ok := periodFormError(err); ok {
			s.respondPeriodMutation(w, r, &view.Toast{Kind: "error", Message: msg})
			return
		}
		s.serverError(w, r, err)
		return
	}
	s.respondPeriodMutation(w, r, &view.Toast{
		Kind:         "success",
		Message:      "Period ended.",
		ActionLabel:  "Edit",
		ActionURL:    fmt.Sprintf("/periods/%d/sheet", p.ID),
		ActionMethod: "get",
		ActionTarget: "#action-dialog",
	})
}

func (s *Server) handlePeriodEditPage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		s.notFound(w)
		return
	}
	p, err := s.store.GetPeriod(r.Context(), id)
	if errors.Is(err, period.ErrNotFound) {
		s.notFound(w)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data, err := s.buildPage(r.Context(), nonceFrom(r.Context()), nil)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	data.PeriodEdit = &view.PeriodEditView{
		ID:        p.ID,
		StartDate: p.StartDate,
		EndDate:   p.EndDate,
		Notes:     p.Notes,
		MaxDate:   s.todayISO(),
	}
	s.renderSheet(w, r, "period-edit", data)
}

func (s *Server) handleUpdatePeriod(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		s.notFound(w)
		return
	}
	if err := r.ParseForm(); err != nil {
		s.badRequest(w, "Couldn't read that form. Try again.")
		return
	}
	today := s.todayISO()
	startDate := strings.TrimSpace(r.FormValue("start_date"))
	endDate := strings.TrimSpace(r.FormValue("end_date"))
	notes := strings.TrimSpace(r.FormValue("notes"))

	_, err = s.store.UpdatePeriod(r.Context(), id, startDate, endDate, notes, today)
	if errors.Is(err, period.ErrNotFound) {
		s.notFound(w)
		return
	}
	if err != nil {
		if msg, field, ok := periodFormError(err); ok {
			s.respondPeriodEditError(w, r, id, startDate, endDate, notes, today, msg, field)
			return
		}
		s.serverError(w, r, err)
		return
	}
	s.respondPeriodMutation(w, r, &view.Toast{
		Kind:    "success",
		Message: "Period updated.",
	})
}

func (s *Server) handleDeletePeriod(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		s.notFound(w)
		return
	}
	_, err = s.store.DeletePeriod(r.Context(), id, s.clock.Now().UTC())
	if errors.Is(err, period.ErrNotFound) {
		s.notFound(w)
		return
	}
	if err != nil && !errors.Is(err, period.ErrAlreadyDeleted) {
		s.serverError(w, r, err)
		return
	}
	s.respondPeriodMutation(w, r, &view.Toast{
		Kind:         "success",
		Message:      "Period deleted.",
		ActionLabel:  "Undo",
		ActionURL:    fmt.Sprintf("/periods/%d/restore", id),
		ActionMethod: "post",
		ActionTarget: "#insights-body",
		DurationMS:   8000,
	})
}

func (s *Server) handleRestorePeriod(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		s.notFound(w)
		return
	}
	_, err = s.store.RestorePeriod(r.Context(), id, s.todayISO())
	if errors.Is(err, period.ErrNotFound) {
		s.notFound(w)
		return
	}
	if err != nil {
		if msg, _, ok := periodFormError(err); ok {
			s.respondPeriodMutation(w, r, &view.Toast{Kind: "info", Message: msg})
			return
		}
		s.serverError(w, r, err)
		return
	}
	s.respondPeriodMutation(w, r, &view.Toast{
		Kind:    "success",
		Message: "Period restored.",
	})
}

func onInsights(r *http.Request) bool {
	current := r.Header.Get("HX-Current-URL")
	if current == "" {
		current = r.Referer()
	}
	return strings.Contains(current, "/insights")
}

func (s *Server) respondPeriodMutation(w http.ResponseWriter, r *http.Request, toast *view.Toast) {
	if !isHTMX(r) {
		http.Redirect(w, r, "/insights?view=mother", http.StatusSeeOther)
		return
	}
	if onInsights(r) {
		rangeDays := parseInsightsRange(r.URL.Query().Get("range"))
		metric := strings.TrimSpace(r.URL.Query().Get("growth"))
		calMonth := r.URL.Query().Get("month")
		insights, err := s.buildInsights(r.Context(), "mother", rangeDays, metric, calMonth)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data, err := s.buildPage(r.Context(), nonceFrom(r.Context()), toast)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		data.View = "insights"
		data.Insights = insights
		s.writeFragments(w, r, http.StatusOK, "insights-body", data, false, []string{"toast-oob"}, "sheet-saved", true, "#insights-body", "outerHTML")
		return
	}
	s.respond(w, r, mutateResponse{
		Primary:          "status-strip",
		Toast:            toast,
		Trigger:          "sheet-saved",
		TriggerAfterSwap: true,
		Redirect:         "/insights?view=mother",
	})
}

func (s *Server) respondPeriodSheetError(w http.ResponseWriter, r *http.Request, startDate, endDate, notes, maxDate, message, field string) {
	sheet := &view.PeriodSheetView{
		StartDate:  startDate,
		EndDate:    endDate,
		Notes:      notes,
		MaxDate:    maxDate,
		Error:      message,
		ErrorField: field,
	}
	s.respond(w, r, mutateResponse{
		Status:   http.StatusUnprocessableEntity,
		Primary:  "period-sheet",
		Retarget: "#action-dialog",
		Reswap:   "innerHTML",
		Apply:    func(data *view.PageData) { data.PeriodSheet = sheet },
	})
}

func (s *Server) respondPeriodEditError(w http.ResponseWriter, r *http.Request, id int64, startDate, endDate, notes, maxDate, message, field string) {
	edit := &view.PeriodEditView{
		ID:         id,
		StartDate:  startDate,
		EndDate:    endDate,
		Notes:      notes,
		MaxDate:    maxDate,
		Error:      message,
		ErrorField: field,
	}
	s.respond(w, r, mutateResponse{
		Status:   http.StatusUnprocessableEntity,
		Primary:  "period-edit",
		Retarget: "#action-dialog",
		Reswap:   "innerHTML",
		Apply:    func(data *view.PageData) { data.PeriodEdit = edit },
	})
}

func periodFormError(err error) (message, field string, ok bool) {
	var ve *period.ValidationError
	if errors.As(err, &ve) {
		return ve.Message, ve.Field, true
	}
	switch {
	case errors.Is(err, period.ErrAlreadyActive):
		return "A period is already active. End it before starting another.", "start_date", true
	case errors.Is(err, period.ErrOverlap):
		return "Those dates overlap another logged period.", "start_date", true
	default:
		return "", "", false
	}
}
