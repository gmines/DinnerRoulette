package database

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/go-sql-driver/mysql"

	"dinner-roulette/models"
)

//go:embed seed_meals.json
var seedMealsJSON []byte

// Open connects to MySQL using dsn, makes sure the schema exists, and seeds
// the built-in meals the first time it runs against an empty Meals table.
func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}
	cfg.ParseTime = true
	cfg.Loc = time.UTC
	cfg.MultiStatements = false

	connector, err := mysql.NewConnector(cfg)
	if err != nil {
		return nil, fmt.Errorf("mysql connector: %w", err)
	}
	db := sql.OpenDB(connector)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := pingWithRetry(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	if err := Migrate(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	if err := Seed(ctx, db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// pingWithRetry gives MySQL a little time to come up when started alongside
// the server (docker compose, k8s).
func pingWithRetry(ctx context.Context, db *sql.DB) error {
	var err error
	for attempt := 1; attempt <= 10; attempt++ {
		if err = db.PingContext(ctx); err == nil {
			return nil
		}
		log.Printf("database not ready (attempt %d): %v", attempt, err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	return fmt.Errorf("database unreachable: %w", err)
}

var schema = []string{
	// ActiveName is NULL for removed meals, so the unique index only blocks
	// duplicate names among meals still in rotation.
	`CREATE TABLE IF NOT EXISTS Meals (
		ID          BIGINT AUTO_INCREMENT PRIMARY KEY,
		Name        VARCHAR(120) NOT NULL,
		Description TEXT NOT NULL,
		Ingredients JSON NOT NULL,
		PrepMinutes INT NOT NULL,
		Source      ENUM('builtin','user') NOT NULL DEFAULT 'user',
		Active      BOOLEAN NOT NULL DEFAULT TRUE,
		ActiveName  VARCHAR(120) GENERATED ALWAYS AS (IF(Active, Name, NULL)) STORED,
		CreatedAt   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UpdatedAt   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE KEY uq_meals_active_name (ActiveName),
		KEY idx_meals_active (Active)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,

	`CREATE TABLE IF NOT EXISTS Weeks (
		ID        BIGINT AUTO_INCREMENT PRIMARY KEY,
		WeekStart DATE NOT NULL,
		CreatedAt DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		UpdatedAt DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		UNIQUE KEY uq_weeks_start (WeekStart)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,

	`CREATE TABLE IF NOT EXISTS WeekMeals (
		WeekID   BIGINT NOT NULL,
		DayIndex TINYINT NOT NULL,
		MealID   BIGINT NOT NULL,
		PRIMARY KEY (WeekID, DayIndex),
		CONSTRAINT fk_weekmeals_week FOREIGN KEY (WeekID) REFERENCES Weeks(ID) ON DELETE CASCADE,
		CONSTRAINT fk_weekmeals_meal FOREIGN KEY (MealID) REFERENCES Meals(ID),
		CONSTRAINT chk_weekmeals_day CHECK (DayIndex BETWEEN 0 AND 6)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci`,
}

func Migrate(ctx context.Context, db *sql.DB) error {
	for _, stmt := range schema {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	return nil
}

// SeedMeals returns the built-in meal list shipped with the binary.
func SeedMeals() ([]models.MealInput, error) {
	var meals []models.MealInput
	if err := json.Unmarshal(seedMealsJSON, &meals); err != nil {
		return nil, fmt.Errorf("parse seed_meals.json: %w", err)
	}
	return meals, nil
}

// Seed loads the built-in meals only when the Meals table has never had a
// row. Removed meals stay as rows, so this never re-adds something a user
// took out of rotation.
func Seed(ctx context.Context, db *sql.DB) error {
	// Several replicas may start at once; a named lock makes sure only one
	// of them seeds. GET_LOCK is per-connection, so pin one.
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	var got sql.NullInt64
	if err := conn.QueryRowContext(ctx, "SELECT GET_LOCK('dinner_roulette_seed', 30)").Scan(&got); err != nil {
		return fmt.Errorf("seed lock: %w", err)
	}
	if got.Int64 != 1 {
		return fmt.Errorf("seed lock: timed out")
	}
	defer conn.ExecContext(context.Background(), "SELECT RELEASE_LOCK('dinner_roulette_seed')")

	var n int
	if err := conn.QueryRowContext(ctx, "SELECT COUNT(*) FROM Meals").Scan(&n); err != nil {
		return fmt.Errorf("seed count: %w", err)
	}
	if n > 0 {
		return nil
	}

	meals, err := SeedMeals()
	if err != nil {
		return err
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, m := range meals {
		m, err := m.Clean()
		if err != nil {
			return fmt.Errorf("seed meal %q: %w", m.Name, err)
		}
		ingredients, err := json.Marshal(m.Ingredients)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx,
			`INSERT INTO Meals (Name, Description, Ingredients, PrepMinutes, Source) VALUES (?, ?, ?, ?, ?)`,
			m.Name, m.Description, string(ingredients), m.PrepMinutes, models.SourceBuiltin)
		if err != nil {
			return fmt.Errorf("seed meal %q: %w", m.Name, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	log.Printf("seeded %d built-in meals", len(meals))
	return nil
}
