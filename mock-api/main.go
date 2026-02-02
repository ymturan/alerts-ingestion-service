package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"time"
)

type Alert struct {
	Source      string    `json:"source"`
	Severity    string    `json:"severity"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

var sources = []string{"siem-1", "siem-2", "siem-3", "siem-4", "siem-5", "siem-6", "siem-7", "siem-8", "siem-9", "siem-10"}
var severities = []string{"low", "medium", "high", "critical"}

func main() {
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	http.HandleFunc("/alerts", func(w http.ResponseWriter, r *http.Request) {
		// Randomly fail ~30%
		if rnd.Intn(10) < 3 {
			http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
			return
		}

		alert := Alert{
			Source:      sources[rnd.Intn(len(sources))],
			Severity:    severities[rnd.Intn(len(severities))],
			Description: "Suspicious login",
			CreatedAt:   time.Now(),
		}
		resp := map[string][]Alert{"alerts": {alert}}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	log.Println("mock alerts api running on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
