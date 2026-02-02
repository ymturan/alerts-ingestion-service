# alerts-ingestion-service

A simple Go service that fetches alerts from a simulated third-party API, enriches them, stores them in a database, and exposes a basic HTTP API for querying and monitoring. Built to run easily with Docker.

---

## Features

- Periodic ingestion of alerts from a mock upstream API
- Handles API failures gracefully (mock API fails randomly to simulate real-world issues)
- Enriches alerts with:
  - Random IP address
  - Enrichment type (`geo-ip`)
- Stores alerts in a **persistent SQLite database**
- HTTP API endpoints:
  - `GET /alerts` — list stored alerts (supports `limit` and `severity` filters)
  - `POST /sync` — trigger an immediate fetch from the upstream API
  - `GET /health` — check service health, last successful fetch, and recent errors
- Fetch interval is configurable via `FETCH_INTERVAL` environment variable

---

## Requirements

- Go 1.24+
- Docker & Docker Compose

---

## Running the Service

From the project root, run the following:

```bash
docker-compose up --build
```

This starts both services:
- Alerts Service: http://localhost:8080
- Mock API: http://localhost:8081

---

## Example API Usage

List latest alerts (limit 50):
```bash
curl "http://localhost:8080/alerts?limit=50"
```

Filter by severity (e.g., high):
```bash
curl "http://localhost:8080/alerts?severity=high&limit=50"
```

Trigger a manual sync:
```bash
curl -X POST http://localhost:8080/sync
```

Check service health:
```bash
curl http://localhost:8080/health
```

Sample health response:

```json
{
  "status": "ok",
  "last_successful_sync": "2026-02-02T06:15:30.635711465Z",
  "last_error": ""
}
```

---

## Running the Test Script

A `test.sh` is provided to quickly verify the service:

```bash
chmod +x test.sh
./test.sh
```

This script will:
- Trigger a manual sync
- Wait a few seconds for sync to complete
- List the latest 5 alerts
- Check the service health

---

## Notes

- **Database:** Alerts are stored in a lightweight SQLite database (`alerts.db`). This keeps things simple and self-contained while still allowing persistence between restarts.
- **Mock API:** Randomly fails ~30% of the time to simulate upstream issues, showing that the ingestion service handles errors gracefully.
- **Configuration:** Fetch interval and upstream URL can be adjusted via environment variables without changing the code.
- **Extensible:** The service is intentionally minimal, making it easy to extend with new enrichment types, storage options, or alert sources.