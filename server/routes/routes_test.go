package routes

// Integration tests against a real MySQL. They're skipped unless
// TEST_DATABASE_URL is set, e.g.:
//
//   podman run -d --name dr-test-mysql -e MYSQL_ROOT_PASSWORD=testpw \
//     -e MYSQL_DATABASE=dinner_roulette_test -p 127.0.0.1:33061:3306 mysql:8.0
//   TEST_DATABASE_URL='root:testpw@tcp(127.0.0.1:33061)/dinner_roulette_test' go test ./...
//
// Each test drops and recreates the tables, so never point this at real data.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"dinner-roulette/database"
	"dinner-roulette/models"
	"dinner-roulette/store"
)

func setup(t *testing.T) (http.Handler, *sql.DB) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	db, err := database.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	for _, tbl := range []string{"WeekMeals", "Weeks", "Meals"} {
		if _, err := db.Exec("DROP TABLE IF EXISTS " + tbl); err != nil {
			t.Fatal(err)
		}
	}
	if err := database.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := database.Seed(ctx, db); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return New(store.New(db)), db
}

func do(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeInto[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %q: %v", rec.Body.String(), err)
	}
	return v
}

func wantStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d; body: %s", rec.Code, want, rec.Body.String())
	}
}

func idList(meals []models.Meal) string {
	s := ""
	for i, m := range meals {
		if i > 0 {
			s += ","
		}
		s += fmt.Sprint(m.ID)
	}
	return s
}

func TestSeedLoadsBuiltins(t *testing.T) {
	h, _ := setup(t)
	rec := do(t, h, "GET", "/meals", nil)
	wantStatus(t, rec, http.StatusOK)
	meals := decodeInto[[]models.Meal](t, rec)
	seed, _ := database.SeedMeals()
	if len(meals) != len(seed) {
		t.Fatalf("got %d meals, want %d", len(meals), len(seed))
	}
	for _, m := range meals {
		if m.Source != models.SourceBuiltin || !m.Active || len(m.Ingredients) == 0 || m.PrepMinutes == 0 {
			t.Errorf("bad seeded meal: %+v", m)
		}
	}
}

func TestSpinExcludesKeptAndAvoided(t *testing.T) {
	h, _ := setup(t)
	rec := do(t, h, "GET", "/meals/spin?count=7", nil)
	wantStatus(t, rec, http.StatusOK)
	first := decodeInto[[]models.Meal](t, rec)
	if len(first) != 7 {
		t.Fatalf("got %d meals", len(first))
	}
	keep, avoid := first[:4], first[4:]

	for range 20 {
		rec = do(t, h, "GET", "/meals/spin?count=3&keep="+idList(keep)+"&avoid="+idList(avoid), nil)
		wantStatus(t, rec, http.StatusOK)
		got := decodeInto[[]models.Meal](t, rec)
		if len(got) != 3 {
			t.Fatalf("got %d meals", len(got))
		}
		seen := map[int64]bool{}
		for _, m := range append(append([]models.Meal{}, keep...), avoid...) {
			seen[m.ID] = true
		}
		for _, m := range got {
			if seen[m.ID] {
				t.Fatalf("spin returned excluded or duplicate meal %d", m.ID)
			}
			seen[m.ID] = true
		}
	}
}

func TestSpinSmallPoolReusesAvoided(t *testing.T) {
	h, db := setup(t)
	// Leave exactly 7 meals in rotation.
	if _, err := db.Exec("UPDATE Meals SET Active = FALSE WHERE ID > (SELECT m FROM (SELECT MIN(ID)+6 AS m FROM Meals) x)"); err != nil {
		t.Fatal(err)
	}
	first := decodeInto[[]models.Meal](t, do(t, h, "GET", "/meals/spin?count=7", nil))
	keep, avoid := first[:5], first[5:]
	rec := do(t, h, "GET", "/meals/spin?count=2&keep="+idList(keep)+"&avoid="+idList(avoid), nil)
	wantStatus(t, rec, http.StatusOK)
	if got := decodeInto[[]models.Meal](t, rec); len(got) != 2 {
		t.Fatalf("got %d meals, want 2", len(got))
	}

	// Only 6 left: can't fill a week.
	do(t, h, "DELETE", fmt.Sprintf("/meals/%d", first[0].ID), nil)
	wantStatus(t, do(t, h, "GET", "/meals/spin?count=7", nil), http.StatusConflict)
}

func TestSpinRejectsBadParams(t *testing.T) {
	h, _ := setup(t)
	for _, q := range []string{"", "count=0", "count=8", "count=x", "count=3&keep=1,abc", "count=3&avoid=-1"} {
		wantStatus(t, do(t, h, "GET", "/meals/spin?"+q, nil), http.StatusBadRequest)
	}
}

func TestMealEditorLifecycle(t *testing.T) {
	h, _ := setup(t)
	in := models.MealInput{
		Name:        "Grandma's Goulash",
		Description: "The one everyone asks for.",
		Ingredients: []string{"1 lb ground beef", "", "2 cups elbow macaroni"},
		PrepMinutes: 40,
	}
	rec := do(t, h, "POST", "/meals", in)
	wantStatus(t, rec, http.StatusCreated)
	m := decodeInto[models.Meal](t, rec)
	if m.Source != models.SourceUser || len(m.Ingredients) != 2 {
		t.Fatalf("created meal = %+v", m)
	}

	// Case-insensitive duplicate names are blocked.
	dup := in
	dup.Name = "grandma's goulash"
	wantStatus(t, do(t, h, "POST", "/meals", dup), http.StatusConflict)

	// Validation errors come back as 400 with a message.
	rec = do(t, h, "POST", "/meals", models.MealInput{Name: "", PrepMinutes: 10})
	wantStatus(t, rec, http.StatusBadRequest)

	// Update.
	in.PrepMinutes = 35
	rec = do(t, h, "PUT", fmt.Sprintf("/meals/%d", m.ID), in)
	wantStatus(t, rec, http.StatusOK)
	if got := decodeInto[models.Meal](t, rec); got.PrepMinutes != 35 {
		t.Fatalf("update not applied: %+v", got)
	}
	// Saving with no changes is still a 200.
	wantStatus(t, do(t, h, "PUT", fmt.Sprintf("/meals/%d", m.ID), in), http.StatusOK)

	// Remove, then it's gone from the list and can't be edited.
	wantStatus(t, do(t, h, "DELETE", fmt.Sprintf("/meals/%d", m.ID), nil), http.StatusNoContent)
	for _, lm := range decodeInto[[]models.Meal](t, do(t, h, "GET", "/meals", nil)) {
		if lm.ID == m.ID {
			t.Fatal("removed meal still listed")
		}
	}
	wantStatus(t, do(t, h, "PUT", fmt.Sprintf("/meals/%d", m.ID), in), http.StatusNotFound)
	wantStatus(t, do(t, h, "DELETE", fmt.Sprintf("/meals/%d", m.ID), nil), http.StatusNotFound)

	// The name is free again once the old one is removed.
	wantStatus(t, do(t, h, "POST", "/meals", in), http.StatusCreated)

	// Unknown fields are rejected.
	wantStatus(t, do(t, h, "POST", "/meals", map[string]any{"name": "X", "prep_minutes": 5, "evil": true}), http.StatusBadRequest)
}

func TestBuiltinMealsCanBeEditedAndRemoved(t *testing.T) {
	h, _ := setup(t)
	meals := decodeInto[[]models.Meal](t, do(t, h, "GET", "/meals", nil))
	b := meals[0]
	rec := do(t, h, "PUT", fmt.Sprintf("/meals/%d", b.ID), models.MealInput{
		Name: b.Name, Description: "Our version", Ingredients: b.Ingredients, PrepMinutes: b.PrepMinutes,
	})
	wantStatus(t, rec, http.StatusOK)
	got := decodeInto[models.Meal](t, rec)
	if got.Description != "Our version" || got.Source != models.SourceBuiltin {
		t.Fatalf("got %+v", got)
	}
	wantStatus(t, do(t, h, "DELETE", fmt.Sprintf("/meals/%d", b.ID), nil), http.StatusNoContent)
}

func TestWeeksSaveReplaceAndHistory(t *testing.T) {
	h, _ := setup(t)
	meals := decodeInto[[]models.Meal](t, do(t, h, "GET", "/meals", nil))
	ids := func(off int) []int64 {
		out := make([]int64, 7)
		for i := range out {
			out[i] = meals[off+i].ID
		}
		return out
	}

	// Not saved yet.
	wantStatus(t, do(t, h, "GET", "/weeks/2026-11-30", nil), http.StatusNotFound)

	// Save, then save again for the same week: replaces, no duplicate.
	wantStatus(t, do(t, h, "PUT", "/weeks/2026-11-30", map[string]any{"meal_ids": ids(0)}), http.StatusOK)
	rec := do(t, h, "PUT", "/weeks/2026-11-30", map[string]any{"meal_ids": ids(7)})
	wantStatus(t, rec, http.StatusOK)
	w := decodeInto[models.Week](t, rec)
	if w.WeekStart != "2026-11-30" || len(w.Meals) != 7 || w.Meals[0].ID != meals[7].ID || w.Meals[6].ID != meals[13].ID {
		t.Fatalf("week = %+v", w)
	}

	// A removed meal still shows up in the saved week.
	wantStatus(t, do(t, h, "DELETE", fmt.Sprintf("/meals/%d", meals[7].ID), nil), http.StatusNoContent)
	w = decodeInto[models.Week](t, do(t, h, "GET", "/weeks/2026-11-30", nil))
	if w.Meals[0].ID != meals[7].ID || w.Meals[0].Active {
		t.Fatalf("removed meal missing from history: %+v", w.Meals[0])
	}
	// And an old week containing it can be saved again ("use this week again").
	wantStatus(t, do(t, h, "PUT", "/weeks/2026-12-07", map[string]any{"meal_ids": ids(7)}), http.StatusOK)

	// Bad requests.
	wantStatus(t, do(t, h, "PUT", "/weeks/2026-12-01", map[string]any{"meal_ids": ids(0)}), http.StatusBadRequest) // Tuesday
	wantStatus(t, do(t, h, "PUT", "/weeks/2026-11-30", map[string]any{"meal_ids": ids(0)[:6]}), http.StatusBadRequest)
	dupIDs := ids(0)
	dupIDs[6] = dupIDs[0]
	wantStatus(t, do(t, h, "PUT", "/weeks/2026-11-30", map[string]any{"meal_ids": dupIDs}), http.StatusBadRequest)
	unknown := ids(0)
	unknown[3] = 999999
	wantStatus(t, do(t, h, "PUT", "/weeks/2026-11-30", map[string]any{"meal_ids": unknown}), http.StatusBadRequest)
}

func TestWeeksPagination(t *testing.T) {
	h, _ := setup(t)
	meals := decodeInto[[]models.Meal](t, do(t, h, "GET", "/meals", nil))
	ids := make([]int64, 7)
	for i := range ids {
		ids[i] = meals[i].ID
	}
	// 25 consecutive Mondays starting 2025-01-06.
	mondays := []string{}
	d := "2025-01-06"
	for range 25 {
		mondays = append(mondays, d)
		wantStatus(t, do(t, h, "PUT", "/weeks/"+d, map[string]any{"meal_ids": ids}), http.StatusOK)
		tm, _ := models.ParseWeekStart(d)
		d = tm.AddDate(0, 0, 7).Format(models.DateLayout)
	}

	type page struct {
		Weeks   []models.Week `json:"weeks"`
		HasMore bool          `json:"has_more"`
	}
	var all []models.Week
	for p := 1; ; p++ {
		rec := do(t, h, "GET", fmt.Sprintf("/weeks?page=%d", p), nil)
		wantStatus(t, rec, http.StatusOK)
		pg := decodeInto[page](t, rec)
		all = append(all, pg.Weeks...)
		if !pg.HasMore {
			break
		}
		if p > 5 {
			t.Fatal("pagination never ended")
		}
	}
	if len(all) != 25 {
		t.Fatalf("got %d weeks, want 25", len(all))
	}
	if all[0].WeekStart != mondays[24] || all[24].WeekStart != mondays[0] {
		t.Fatalf("not newest first: %s .. %s", all[0].WeekStart, all[24].WeekStart)
	}
	for _, w := range all {
		if len(w.Meals) != 7 || w.Meals[0].ID == 0 {
			t.Fatalf("week %s missing meals", w.WeekStart)
		}
	}
	wantStatus(t, do(t, h, "GET", "/weeks?page=0", nil), http.StatusBadRequest)
	wantStatus(t, do(t, h, "GET", "/weeks?size=500", nil), http.StatusBadRequest)
}
