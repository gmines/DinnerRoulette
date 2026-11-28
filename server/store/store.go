package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"dinner-roulette/models"
)

var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("a meal with that name already exists")
	ErrNoMeals   = errors.New("not enough meals in the pool")
	ErrBadMeal   = errors.New("unknown meal in week")
)

const mysqlDupEntry = 1062

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store { return &Store{db: db} }

const mealColumns = "ID, Name, Description, Ingredients, PrepMinutes, Source, Active"

type rowScanner interface{ Scan(dest ...any) error }

func scanMeal(r rowScanner) (models.Meal, error) {
	var m models.Meal
	var ingredients []byte
	if err := r.Scan(&m.ID, &m.Name, &m.Description, &ingredients, &m.PrepMinutes, &m.Source, &m.Active); err != nil {
		return m, err
	}
	if err := json.Unmarshal(ingredients, &m.Ingredients); err != nil {
		return m, fmt.Errorf("meal %d ingredients: %w", m.ID, err)
	}
	if m.Ingredients == nil {
		m.Ingredients = []string{}
	}
	return m, nil
}

func scanMeals(rows *sql.Rows) ([]models.Meal, error) {
	defer rows.Close()
	meals := []models.Meal{}
	for rows.Next() {
		m, err := scanMeal(rows)
		if err != nil {
			return nil, err
		}
		meals = append(meals, m)
	}
	return meals, rows.Err()
}

func isDup(err error) bool {
	var me *mysql.MySQLError
	return errors.As(err, &me) && me.Number == mysqlDupEntry
}

// placeholders returns "?,?,?" for n args.
func placeholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func int64Args(ids []int64) []any {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return args
}

// ListMeals returns every meal still in rotation, alphabetically.
func (s *Store) ListMeals(ctx context.Context) ([]models.Meal, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT "+mealColumns+" FROM Meals WHERE Active ORDER BY Name")
	if err != nil {
		return nil, err
	}
	return scanMeals(rows)
}

func (s *Store) GetMeal(ctx context.Context, id int64) (models.Meal, error) {
	m, err := scanMeal(s.db.QueryRowContext(ctx,
		"SELECT "+mealColumns+" FROM Meals WHERE ID = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return m, ErrNotFound
	}
	return m, err
}

func (s *Store) CreateMeal(ctx context.Context, in models.MealInput) (models.Meal, error) {
	ingredients, err := json.Marshal(in.Ingredients)
	if err != nil {
		return models.Meal{}, err
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO Meals (Name, Description, Ingredients, PrepMinutes, Source) VALUES (?, ?, ?, ?, ?)`,
		in.Name, in.Description, string(ingredients), in.PrepMinutes, models.SourceUser)
	if isDup(err) {
		return models.Meal{}, ErrDuplicate
	}
	if err != nil {
		return models.Meal{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return models.Meal{}, err
	}
	return s.GetMeal(ctx, id)
}

// UpdateMeal edits a meal that is still in rotation. Built-in meals can be
// edited too; they keep their source.
func (s *Store) UpdateMeal(ctx context.Context, id int64, in models.MealInput) (models.Meal, error) {
	ingredients, err := json.Marshal(in.Ingredients)
	if err != nil {
		return models.Meal{}, err
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE Meals SET Name = ?, Description = ?, Ingredients = ?, PrepMinutes = ? WHERE ID = ? AND Active`,
		in.Name, in.Description, string(ingredients), in.PrepMinutes, id)
	if isDup(err) {
		return models.Meal{}, ErrDuplicate
	}
	if err != nil {
		return models.Meal{}, err
	}
	// RowsAffected is 0 both for "no such meal" and "nothing changed", so
	// confirm by reading it back.
	if n, _ := res.RowsAffected(); n == 0 {
		m, err := s.GetMeal(ctx, id)
		if err != nil {
			return m, err
		}
		if !m.Active {
			return m, ErrNotFound
		}
		return m, nil
	}
	return s.GetMeal(ctx, id)
}

// RemoveMeal takes a meal out of rotation. The row stays so saved weeks
// that used it still show it.
func (s *Store) RemoveMeal(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, "UPDATE Meals SET Active = FALSE WHERE ID = ? AND Active", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// Spin picks count random active meals that aren't in keep. It first tries
// to also skip avoid (the meals being replaced) so the same dinner doesn't
// come straight back; if the pool is too small for that it lets them back in.
func (s *Store) Spin(ctx context.Context, count int, keep, avoid []int64) ([]models.Meal, error) {
	if count <= 0 {
		return []models.Meal{}, nil
	}

	pick := func(exclude []int64, n int) ([]models.Meal, error) {
		q := "SELECT " + mealColumns + " FROM Meals WHERE Active"
		args := int64Args(exclude)
		if len(exclude) > 0 {
			q += " AND ID NOT IN (" + placeholders(len(exclude)) + ")"
		}
		q += " ORDER BY RAND() LIMIT ?"
		args = append(args, n)
		rows, err := s.db.QueryContext(ctx, q, args...)
		if err != nil {
			return nil, err
		}
		return scanMeals(rows)
	}

	exclude := append(append([]int64{}, keep...), avoid...)
	got, err := pick(exclude, count)
	if err != nil {
		return nil, err
	}
	if len(got) < count {
		exclude = append([]int64{}, keep...)
		for _, m := range got {
			exclude = append(exclude, m.ID)
		}
		more, err := pick(exclude, count-len(got))
		if err != nil {
			return nil, err
		}
		got = append(got, more...)
	}
	if len(got) < count {
		return got, ErrNoMeals
	}
	return got, nil
}

// SaveWeek creates or replaces the menu for the week starting weekStart.
func (s *Store) SaveWeek(ctx context.Context, weekStart time.Time, mealIDs []int64) (models.Week, error) {
	if len(mealIDs) != models.DaysPerWeek {
		return models.Week{}, fmt.Errorf("need %d meals, got %d", models.DaysPerWeek, len(mealIDs))
	}
	start := weekStart.Format(models.DateLayout)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return models.Week{}, err
	}
	defer tx.Rollback()

	// Any meal that exists is fine, including removed ones, so an old week
	// can be reused as-is.
	unique := map[int64]struct{}{}
	for _, id := range mealIDs {
		unique[id] = struct{}{}
	}
	ids := make([]int64, 0, len(unique))
	for id := range unique {
		ids = append(ids, id)
	}
	var found int
	if err := tx.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM Meals WHERE ID IN ("+placeholders(len(ids))+")",
		int64Args(ids)...).Scan(&found); err != nil {
		return models.Week{}, err
	}
	if found != len(ids) {
		return models.Week{}, ErrBadMeal
	}

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO Weeks (WeekStart) VALUES (?) ON DUPLICATE KEY UPDATE UpdatedAt = CURRENT_TIMESTAMP`,
		start); err != nil {
		return models.Week{}, err
	}
	var weekID int64
	if err := tx.QueryRowContext(ctx, "SELECT ID FROM Weeks WHERE WeekStart = ? FOR UPDATE", start).
		Scan(&weekID); err != nil {
		return models.Week{}, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM WeekMeals WHERE WeekID = ?", weekID); err != nil {
		return models.Week{}, err
	}
	for day, mealID := range mealIDs {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO WeekMeals (WeekID, DayIndex, MealID) VALUES (?, ?, ?)",
			weekID, day, mealID); err != nil {
			return models.Week{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return models.Week{}, err
	}
	return s.GetWeek(ctx, weekStart)
}

func (s *Store) GetWeek(ctx context.Context, weekStart time.Time) (models.Week, error) {
	var w models.Week
	var start time.Time
	err := s.db.QueryRowContext(ctx,
		"SELECT ID, WeekStart, UpdatedAt FROM Weeks WHERE WeekStart = ?",
		weekStart.Format(models.DateLayout)).Scan(&w.ID, &start, &w.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return w, ErrNotFound
	}
	if err != nil {
		return w, err
	}
	w.WeekStart = start.Format(models.DateLayout)
	weeks := []models.Week{w}
	if err := s.attachMeals(ctx, weeks); err != nil {
		return w, err
	}
	return weeks[0], nil
}

// ListWeeks returns saved weeks newest first. hasMore reports whether
// another page exists after this one.
func (s *Store) ListWeeks(ctx context.Context, limit, offset int) (weeks []models.Week, hasMore bool, err error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT ID, WeekStart, UpdatedAt FROM Weeks ORDER BY WeekStart DESC LIMIT ? OFFSET ?",
		limit+1, offset)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	weeks = []models.Week{}
	for rows.Next() {
		var w models.Week
		var start time.Time
		if err := rows.Scan(&w.ID, &start, &w.UpdatedAt); err != nil {
			return nil, false, err
		}
		w.WeekStart = start.Format(models.DateLayout)
		weeks = append(weeks, w)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	if len(weeks) > limit {
		weeks, hasMore = weeks[:limit], true
	}
	if err := s.attachMeals(ctx, weeks); err != nil {
		return nil, false, err
	}
	return weeks, hasMore, nil
}

func (s *Store) attachMeals(ctx context.Context, weeks []models.Week) error {
	if len(weeks) == 0 {
		return nil
	}
	byID := make(map[int64]*models.Week, len(weeks))
	ids := make([]int64, len(weeks))
	for i := range weeks {
		weeks[i].Meals = make([]models.Meal, models.DaysPerWeek)
		byID[weeks[i].ID] = &weeks[i]
		ids[i] = weeks[i].ID
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT wm.WeekID, wm.DayIndex, m.ID, m.Name, m.Description, m.Ingredients, m.PrepMinutes, m.Source, m.Active
		FROM WeekMeals wm JOIN Meals m ON m.ID = wm.MealID
		WHERE wm.WeekID IN (`+placeholders(len(ids))+`)`, int64Args(ids)...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var weekID int64
		var day int
		var m models.Meal
		var ingredients []byte
		if err := rows.Scan(&weekID, &day, &m.ID, &m.Name, &m.Description, &ingredients, &m.PrepMinutes, &m.Source, &m.Active); err != nil {
			return err
		}
		if err := json.Unmarshal(ingredients, &m.Ingredients); err != nil {
			return err
		}
		if w := byID[weekID]; w != nil && day >= 0 && day < models.DaysPerWeek {
			w.Meals[day] = m
		}
	}
	return rows.Err()
}
