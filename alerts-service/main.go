package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

type Alert struct {
	ID             int       `json:"id"`
	Source         string    `json:"source"`
	Severity       string    `json:"severity"`
	Description    string    `json:"description"`
	CreatedAt      time.Time `json:"created_at"`
	EnrichmentType string    `json:"enrichment_type"`
	IPAddress      string    `json:"ip_address"`
}

var (
	db            *sql.DB
	lastSuccess   time.Time
	lastError     string
	mu            sync.Mutex
	fetchInterval time.Duration
	rnd           *rand.Rand
	mockAPIURL    string
)

func init() {
	// Use env variables or defaults
	mockAPIURL = os.Getenv("MOCK_API_URL")
	if mockAPIURL == "" {
		mockAPIURL = "http://mock-api:8081/alerts"
	}

	interval := os.Getenv("FETCH_INTERVAL")
	if interval == "" {
		fetchInterval = 10 * time.Second
	} else {
		var err error
		fetchInterval, err = time.ParseDuration(interval)
		if err != nil {
			fetchInterval = 10 * time.Second
		}
	}

	// Modern random generator
	rnd = rand.New(rand.NewSource(time.Now().UnixNano()))
}

func main() {
	var err error
	db, err = sql.Open("sqlite", "alerts.db")
	if err != nil {
		log.Fatal(err)
	}

	createTable := `
	CREATE TABLE IF NOT EXISTS alerts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		source TEXT,
		severity TEXT,
		description TEXT,
		created_at DATETIME,
		enrichment_type TEXT,
		ip_address TEXT
	);
	`
	if _, err := db.Exec(createTable); err != nil {
		log.Fatal(err)
	}

	// Initial fetch
	go startFetcher()

	http.HandleFunc("/alerts", handleAlerts)
	http.HandleFunc("/sync", handleSync)
	http.HandleFunc("/health", handleHealth)

	log.Println("alerts-ingestion-service running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func startFetcher() {
	ticker := time.NewTicker(fetchInterval)
	defer ticker.Stop()
	for {
		fetchAndStoreAlerts()
		<-ticker.C
	}
}

func fetchAndStoreAlerts() {
	resp, err := http.Get(mockAPIURL)
	mu.Lock()
	defer mu.Unlock()
	if err != nil {
		lastError = err.Error()
		log.Println("fetch error:", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		lastError = fmt.Sprintf("%d %s", resp.StatusCode, resp.Status)
		log.Println("bad response:", lastError)
		return
	}

	var result struct {
		Alerts []Alert `json:"alerts"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		lastError = err.Error()
		log.Println("decode error:", err)
		return
	}

	tx, _ := db.Begin()
	for _, a := range result.Alerts {
		a.EnrichmentType = "geo-ip"
		a.IPAddress = fmt.Sprintf("%d.%d.%d.%d", rnd.Intn(256), rnd.Intn(256), rnd.Intn(256), rnd.Intn(256))

		_, err := tx.Exec(`
			INSERT INTO alerts (source, severity, description, created_at, enrichment_type, ip_address)
			VALUES (?, ?, ?, ?, ?, ?)`,
			a.Source, a.Severity, a.Description, a.CreatedAt, a.EnrichmentType, a.IPAddress,
		)
		if err != nil {
			log.Println("db insert error:", err)
		}
	}
	tx.Commit()
	lastSuccess = time.Now()
	log.Printf("stored %d alerts\n", len(result.Alerts))
	lastError = ""
}

func handleAlerts(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	sev := r.URL.Query().Get("severity")

	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	query := "SELECT id, source, severity, description, created_at, enrichment_type, ip_address FROM alerts"
	args := []interface{}{}
	if sev != "" {
		query += " WHERE severity = ?"
		args = append(args, sev)
	}
	query += " ORDER BY created_at DESC LIMIT ?"
	args = append(args, limit)

	rows, err := db.Query(query, args...)
	if err != nil {
		http.Error(w, "db query error", 500)
		return
	}
	defer rows.Close()

	var alerts []Alert
	for rows.Next() {
		var a Alert
		if err := rows.Scan(&a.ID, &a.Source, &a.Severity, &a.Description, &a.CreatedAt, &a.EnrichmentType, &a.IPAddress); err != nil {
			continue
		}
		alerts = append(alerts, a)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(alerts)
}

func handleSync(w http.ResponseWriter, r *http.Request) {
	go fetchAndStoreAlerts()
	w.Write([]byte("sync triggered"))
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	status := "ok"
	if lastError != "" {
		status = "degraded"
	}
	resp := map[string]interface{}{
		"status":               status,
		"last_successful_sync": lastSuccess,
		"last_error":           lastError,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
