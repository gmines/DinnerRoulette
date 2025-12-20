package models

import "time"

type Ingredient struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	AddedDate time.Time `json:"added_date"`
}

type WeeklyMenu struct {
	ID       int      `json:"id"`
	Recipes  []string `json:"recipes"`
	WeekDate string   `json:"week_date"`
}