package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// syncMarketPrice fetches the latest ETF price and saves it to SQLite
func (a *App) syncMarketPrice(ticker string) {
	slog.Info("Starting ETL job", "ticker", ticker)

	url := fmt.Sprintf("https://query1.finance.yahoo.com/v8/finance/chart/%s?interval=1d", ticker)
	
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		slog.Error("Failed to create request", "error", err)
		return
	}
	
	// Add a user agent to prevent API blocks
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := client.Do(req)
	if err != nil {
		slog.Error("Yahoo Finance API request failed", "error", err)
		return
	}
	defer resp.Body.Close()

	var result YahooResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		slog.Error("JSON parse error", "error", err)
		return
	}

	if len(result.Chart.Result) > 0 {
		currentPrice := result.Chart.Result[0].Meta.RegularMarketPrice
		_, err = a.DB.Exec(`INSERT INTO historical_nav (symbol, price) VALUES (?, ?)`, ticker, currentPrice)
		if err != nil {
			slog.Error("Database insert failed", "error", err)
			return
		}
		slog.Info("ETL job completed successfully", "price", currentPrice)
	}
}