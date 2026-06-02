package main

// Factsheet represents the final JSON payload
type Factsheet struct {
	FundName  string                  `json:"fund_name"`
	Ticker    string                  `json:"ticker"`
	NAVPrice  float64                 `json:"nav_price"`
	Breakdown map[string][]Allocation `json:"breakdown"`
}

// Allocation represents a single data point in a category (e.g., Apple in Top Holdings)
type Allocation struct {
	Label  string  `json:"label"`
	Weight float64 `json:"weight"`
}

// YahooResponse maps the JSON from the public Yahoo Finance API
type YahooResponse struct {
	Chart struct {
		Result []struct {
			Meta struct {
				RegularMarketPrice float64 `json:"regularMarketPrice"`
			} `json:"meta"`
		} `json:"result"`
	} `json:"chart"`
}