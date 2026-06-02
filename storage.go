package main

import (
	"database/sql"
	"log/slog"
	"os"

	_ "modernc.org/sqlite"
)

type App struct {
	DB *sql.DB
}

func setupDatabase() *App {
	db, err := sql.Open("sqlite", "./market_data.db")
	if err != nil {
		slog.Error("Database connection failed", "error", err)
		os.Exit(1)
	}

	app := &App{DB: db}
	app.migrate()
	app.seed()

	return app
}

func (a *App) migrate() {
	schema := `
	CREATE TABLE IF NOT EXISTS portfolio_metrics (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		symbol TEXT,
		metric_type TEXT, 
		item_name TEXT,
		allocation_pct REAL
	);
	CREATE TABLE IF NOT EXISTS historical_nav (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		symbol TEXT,
		recorded_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		price REAL
	);`

	if _, err := a.DB.Exec(schema); err != nil {
		slog.Error("Migration failed", "error", err)
		os.Exit(1)
	}
}

func (a *App) seed() {
	var count int
	a.DB.QueryRow(`SELECT COUNT(*) FROM portfolio_metrics`).Scan(&count)
	
	if count == 0 {
		slog.Info("Seeding mock portfolio data...")
		data := []struct {
			symbol, mType, name string
			pct                 float64
		}{
			{"URTH", "Geographic", "United States", 68.0},
			{"URTH", "Geographic", "Japan", 6.2},
			{"URTH", "Sector", "Information Technology", 24.5},
			{"URTH", "Sector", "Health Care", 13.2},
			{"URTH", "Market Capitalization", "Large Cap", 85.0},
		}

		stmt, _ := a.DB.Prepare(`INSERT INTO portfolio_metrics (symbol, metric_type, item_name, allocation_pct) VALUES (?, ?, ?, ?)`)
		defer stmt.Close()

		for _, item := range data {
			stmt.Exec(item.symbol, item.mType, item.name, item.pct)
		}
	}
}