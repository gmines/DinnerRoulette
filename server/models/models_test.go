package models

import (
	"strings"
	"testing"
)

func TestCleanTrimsAndDropsBlankIngredients(t *testing.T) {
	in := MealInput{
		Name:        "  Tacos  ",
		Description: " yum ",
		Ingredients: []string{" beef ", "", "   ", "cheese"},
		PrepMinutes: 25,
	}
	out, err := in.Clean()
	if err != nil {
		t.Fatal(err)
	}
	if out.Name != "Tacos" || out.Description != "yum" {
		t.Errorf("not trimmed: %+v", out)
	}
	if len(out.Ingredients) != 2 || out.Ingredients[0] != "beef" || out.Ingredients[1] != "cheese" {
		t.Errorf("ingredients = %q", out.Ingredients)
	}
}

func TestCleanRejects(t *testing.T) {
	ok := MealInput{Name: "Tacos", PrepMinutes: 20}
	cases := map[string]func(m *MealInput){
		"blank name":       func(m *MealInput) { m.Name = "   " },
		"long name":        func(m *MealInput) { m.Name = strings.Repeat("a", MaxNameLen+1) },
		"zero prep":        func(m *MealInput) { m.PrepMinutes = 0 },
		"huge prep":        func(m *MealInput) { m.PrepMinutes = MaxPrepMinutes + 1 },
		"long description": func(m *MealInput) { m.Description = strings.Repeat("a", MaxDescriptionLen+1) },
		"long ingredient":  func(m *MealInput) { m.Ingredients = []string{strings.Repeat("a", MaxIngredientLen+1)} },
		"too many ingredients": func(m *MealInput) {
			m.Ingredients = make([]string, MaxIngredients+1)
			for i := range m.Ingredients {
				m.Ingredients[i] = "x"
			}
		},
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			m := ok
			mutate(&m)
			if _, err := m.Clean(); !IsValidation(err) {
				t.Errorf("want validation error, got %v", err)
			}
		})
	}
	if _, err := ok.Clean(); err != nil {
		t.Errorf("valid input rejected: %v", err)
	}
}

func TestParseWeekStart(t *testing.T) {
	if _, err := ParseWeekStart("2026-11-30"); err != nil { // Monday
		t.Errorf("monday rejected: %v", err)
	}
	for _, bad := range []string{"2026-11-29", "2026-13-01", "nope", ""} {
		if _, err := ParseWeekStart(bad); !IsValidation(err) {
			t.Errorf("%q: want validation error, got %v", bad, err)
		}
	}
}
