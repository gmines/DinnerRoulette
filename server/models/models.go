package models

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	SourceBuiltin = "builtin"
	SourceUser    = "user"

	DaysPerWeek = 7

	MaxNameLen        = 120
	MaxDescriptionLen = 1000
	MaxIngredients    = 50
	MaxIngredientLen  = 200
	MaxPrepMinutes    = 24 * 60

	DateLayout = "2006-01-02"
)

// Meal is a dinner in the pool. Removed meals stay in the table with
// Active=false so saved weeks that reference them still render.
type Meal struct {
	ID          int64    `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Ingredients []string `json:"ingredients"`
	PrepMinutes int      `json:"prep_minutes"`
	Source      string   `json:"source"`
	Active      bool     `json:"active"`
}

// MealInput is what the editor sends when adding or changing a meal.
type MealInput struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Ingredients []string `json:"ingredients"`
	PrepMinutes int      `json:"prep_minutes"`
}

// Week is a saved 7-day menu. Meals[0] is Monday.
type Week struct {
	ID        int64     `json:"id"`
	WeekStart string    `json:"week_start"`
	Meals     []Meal    `json:"meals"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ValidationError carries a message that is safe to show the user.
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }

func invalid(format string, args ...any) error {
	return &ValidationError{Msg: fmt.Sprintf(format, args...)}
}

func IsValidation(err error) bool {
	var v *ValidationError
	return errors.As(err, &v)
}

// Clean trims the input, drops blank ingredient lines, and checks limits.
func (in MealInput) Clean() (MealInput, error) {
	out := MealInput{
		Name:        strings.TrimSpace(in.Name),
		Description: strings.TrimSpace(in.Description),
		PrepMinutes: in.PrepMinutes,
		Ingredients: []string{},
	}
	for _, ing := range in.Ingredients {
		if ing = strings.TrimSpace(ing); ing != "" {
			out.Ingredients = append(out.Ingredients, ing)
		}
	}

	switch {
	case out.Name == "":
		return out, invalid("Give the meal a name.")
	case len([]rune(out.Name)) > MaxNameLen:
		return out, invalid("Name is too long (max %d characters).", MaxNameLen)
	case len([]rune(out.Description)) > MaxDescriptionLen:
		return out, invalid("Description is too long (max %d characters).", MaxDescriptionLen)
	case out.PrepMinutes < 1 || out.PrepMinutes > MaxPrepMinutes:
		return out, invalid("Prep time should be between 1 minute and 24 hours.")
	case len(out.Ingredients) > MaxIngredients:
		return out, invalid("That's a lot of ingredients (max %d).", MaxIngredients)
	}
	for _, ing := range out.Ingredients {
		if len([]rune(ing)) > MaxIngredientLen {
			return out, invalid("One ingredient line is too long (max %d characters).", MaxIngredientLen)
		}
	}
	return out, nil
}

// ParseWeekStart accepts a YYYY-MM-DD date that falls on a Monday.
func ParseWeekStart(s string) (time.Time, error) {
	d, err := time.Parse(DateLayout, s)
	if err != nil {
		return time.Time{}, invalid("Week start must be a date like 2026-11-30.")
	}
	if d.Weekday() != time.Monday {
		return time.Time{}, invalid("Week start must be a Monday.")
	}
	return d, nil
}
