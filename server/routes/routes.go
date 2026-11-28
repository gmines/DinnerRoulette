package routes

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"dinner-roulette/models"
	"dinner-roulette/store"
)

const (
	maxBodyBytes    = 64 << 10
	defaultPageSize = 10
	maxPageSize     = 50
	maxIDList       = 100
)

type API struct {
	store *store.Store
}

// New wires up all endpoints. Paths have no /api prefix; nginx (and the
// Vite dev server) strip it before proxying.
func New(s *store.Store) http.Handler {
	a := &API{store: s}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /meals", a.listMeals)
	mux.HandleFunc("POST /meals", a.createMeal)
	mux.HandleFunc("GET /meals/spin", a.spin)
	mux.HandleFunc("PUT /meals/{id}", a.updateMeal)
	mux.HandleFunc("DELETE /meals/{id}", a.removeMeal)

	mux.HandleFunc("GET /weeks", a.listWeeks)
	mux.HandleFunc("GET /weeks/{start}", a.getWeek)
	mux.HandleFunc("PUT /weeks/{start}", a.saveWeek)

	return logRequests(mux)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond))
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// fail maps store/validation errors to responses. Unknown errors are logged
// and hidden from the client.
func fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case models.IsValidation(err):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "Not found.")
	case errors.Is(err, store.ErrDuplicate):
		writeError(w, http.StatusConflict, "You already have a meal with that name.")
	case errors.Is(err, store.ErrBadMeal):
		writeError(w, http.StatusBadRequest, "One of those meals doesn't exist anymore.")
	case errors.Is(err, store.ErrNoMeals):
		writeError(w, http.StatusConflict, "There aren't enough meals to fill the week. Add a few more in My Meals.")
	default:
		log.Printf("%s %s: %v", r.Method, r.URL.Path, err)
		writeError(w, http.StatusInternalServerError, "Something went wrong. Please try again.")
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body.")
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "Invalid meal id.")
		return 0, false
	}
	return id, true
}

// parseIDList reads a comma-separated list of positive ids, e.g. "3,8,12".
func parseIDList(s string) ([]int64, error) {
	ids := []int64{}
	if strings.TrimSpace(s) == "" {
		return ids, nil
	}
	for part := range strings.SplitSeq(s, ",") {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || id <= 0 {
			return nil, &models.ValidationError{Msg: "Invalid meal id list."}
		}
		ids = append(ids, id)
	}
	if len(ids) > maxIDList {
		return nil, &models.ValidationError{Msg: "Too many meal ids."}
	}
	return ids, nil
}

func (a *API) listMeals(w http.ResponseWriter, r *http.Request) {
	meals, err := a.store.ListMeals(r.Context())
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, meals)
}

func (a *API) createMeal(w http.ResponseWriter, r *http.Request) {
	var in models.MealInput
	if !decode(w, r, &in) {
		return
	}
	in, err := in.Clean()
	if err != nil {
		fail(w, r, err)
		return
	}
	m, err := a.store.CreateMeal(r.Context(), in)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (a *API) updateMeal(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in models.MealInput
	if !decode(w, r, &in) {
		return
	}
	in, err := in.Clean()
	if err != nil {
		fail(w, r, err)
		return
	}
	m, err := a.store.UpdateMeal(r.Context(), id, in)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (a *API) removeMeal(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := a.store.RemoveMeal(r.Context(), id); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// spin: GET /meals/spin?count=3&keep=1,2,3,4&avoid=5,6,7
func (a *API) spin(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	count, err := strconv.Atoi(q.Get("count"))
	if err != nil || count < 1 || count > models.DaysPerWeek {
		writeError(w, http.StatusBadRequest, "count must be between 1 and 7.")
		return
	}
	keep, err := parseIDList(q.Get("keep"))
	if err != nil {
		fail(w, r, err)
		return
	}
	avoid, err := parseIDList(q.Get("avoid"))
	if err != nil {
		fail(w, r, err)
		return
	}
	meals, err := a.store.Spin(r.Context(), count, keep, avoid)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, meals)
}

type weekPage struct {
	Weeks   []models.Week `json:"weeks"`
	HasMore bool          `json:"has_more"`
}

// listWeeks: GET /weeks?page=1&size=10, newest first, no lookback limit.
func (a *API) listWeeks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, size := 1, defaultPageSize
	if v := q.Get("page"); v != "" {
		p, err := strconv.Atoi(v)
		if err != nil || p < 1 {
			writeError(w, http.StatusBadRequest, "Invalid page.")
			return
		}
		page = p
	}
	if v := q.Get("size"); v != "" {
		s, err := strconv.Atoi(v)
		if err != nil || s < 1 || s > maxPageSize {
			writeError(w, http.StatusBadRequest, "Invalid page size.")
			return
		}
		size = s
	}
	weeks, more, err := a.store.ListWeeks(r.Context(), size, (page-1)*size)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, weekPage{Weeks: weeks, HasMore: more})
}

func (a *API) getWeek(w http.ResponseWriter, r *http.Request) {
	start, err := models.ParseWeekStart(r.PathValue("start"))
	if err != nil {
		fail(w, r, err)
		return
	}
	week, err := a.store.GetWeek(r.Context(), start)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, week)
}

type saveWeekRequest struct {
	MealIDs []int64 `json:"meal_ids"`
}

// saveWeek: PUT /weeks/2026-11-30 {"meal_ids":[7 ids, Monday first]}
func (a *API) saveWeek(w http.ResponseWriter, r *http.Request) {
	start, err := models.ParseWeekStart(r.PathValue("start"))
	if err != nil {
		fail(w, r, err)
		return
	}
	var req saveWeekRequest
	if !decode(w, r, &req) {
		return
	}
	if len(req.MealIDs) != models.DaysPerWeek {
		writeError(w, http.StatusBadRequest, "A week needs exactly 7 meals.")
		return
	}
	seen := map[int64]bool{}
	for _, id := range req.MealIDs {
		if id <= 0 {
			writeError(w, http.StatusBadRequest, "Invalid meal id.")
			return
		}
		if seen[id] {
			writeError(w, http.StatusBadRequest, "Each night needs a different meal.")
			return
		}
		seen[id] = true
	}
	week, err := a.store.SaveWeek(r.Context(), start, req.MealIDs)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, week)
}
