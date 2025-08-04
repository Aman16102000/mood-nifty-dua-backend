package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq"
)

type MarketData struct {
	Date  string  `json:"date"`
	MMI   float64 `json:"mmi"`
	Nifty float64 `json:"nifty"`
}

var db *sql.DB

func main() {
	var err error

	connStr := "host=localhost port=5432 user=dev password=pass: dbname=mmi_data sslmode=disable"
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Error opening DB: %v", err)
	}
	defer db.Close()

	// Test DB
	if err := db.Ping(); err != nil {
		log.Fatalf("DB connection failed: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/data", dataHandler)

	fmt.Println("Server running on :8054")
	log.Fatal(http.ListenAndServe(":8054", enableCors(mux)))
}

func dataHandler(w http.ResponseWriter, r *http.Request) {
	rangeQuery := r.URL.Query().Get("range")
	cutoff := getCutoffDate(rangeQuery)

	query := "SELECT date, mmi, nifty FROM market_index"
	var rows *sql.Rows
	var err error

	if cutoff != "" {
		query += " WHERE date >= $1 ORDER BY date ASC"
		rows, err = db.Query(query, cutoff)
	} else {
		query += " ORDER BY date ASC"
		rows, err = db.Query(query)
	}

	if err != nil {
		http.Error(w, "DB query error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var results []MarketData
	for rows.Next() {
		var d MarketData
		var t time.Time
		if err := rows.Scan(&t, &d.MMI, &d.Nifty); err != nil {
			log.Println("Row scan error:", err)
			continue
		}
		d.Date = t.Format("2006-01-02")
		results = append(results, d)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}

func getCutoffDate(rng string) string {
	now := time.Date(2025, 8, 1, 0, 0, 0, 0, time.UTC)
	switch rng {
	case "1M":
		return now.AddDate(0, -1, 0).Format("2006-01-02")
	case "2M":
		return now.AddDate(0, -2, 0).Format("2006-01-02")
	case "6M":
		return now.AddDate(0, -6, 0).Format("2006-01-02")
	case "1Y":
		return now.AddDate(-1, 0, 0).Format("2006-01-02")
	case "2Y":
		return now.AddDate(-2, 0, 0).Format("2006-01-02")
	default:
		return ""
	}
}

func enableCors(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		h.ServeHTTP(w, r)
	})
}
