package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
)

func main() {
	// Initialize structured logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Setup Database & State
	app := setupDatabase()
	defer app.DB.Close()

	// Trigger background data sync
	go app.syncMarketPrice("URTH")

	// Setup Router (Using Go 1.22+ method matching)
	mux := http.NewServeMux()
	
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status": "online", "docs": "/api/factsheet"}`))
	})

	mux.HandleFunc("GET /api/factsheet", app.ServeFactsheet)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	slog.Info("Server listening", "port", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		slog.Error("Server crashed", "error", err)
	}
}

// ServeFactsheet handles the API request
func (a *App) ServeFactsheet(w http.ResponseWriter, r *http.Request) {
	targetTicker := "URTH"
	w.Header().Set("Content-Type", "application/json")

	data := Factsheet{
		FundName:  "Prisma Global Growth",
		Ticker:    targetTicker,
		Breakdown: make(map[string][]Allocation),
	}

	// Fetch Latest Price
	a.DB.QueryRow(`SELECT price FROM historical_nav WHERE symbol = ? ORDER BY recorded_at DESC LIMIT 1`, targetTicker).Scan(&data.NAVPrice)

	// Fetch Allocations
	rows, err := a.DB.Query(`SELECT metric_type, item_name, allocation_pct FROM portfolio_metrics WHERE symbol = ?`, targetTicker)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var mType, name string
			var pct float64
			if err := rows.Scan(&mType, &name, &pct); err == nil {
				data.Breakdown[mType] = append(data.Breakdown[mType], Allocation{
					Label:  name,
					Weight: pct,
				})
			}
		}
	}

	// Render Output
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(data); err != nil {
		http.Error(w, `{"error": "internal error"}`, http.StatusInternalServerError)
	}
}