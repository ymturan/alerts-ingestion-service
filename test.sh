#!/bin/bash
# test.sh - Quick test script for alerts-ingestion-service
# Works with or without jq

set -e

ALERTS_URL="http://localhost:8080/alerts"
SYNC_URL="http://localhost:8080/sync"
HEALTH_URL="http://localhost:8080/health"

# Function to pretty-print JSON if jq is available
pretty_json() {
  if command -v jq &> /dev/null; then
    jq .
  else
    cat
  fi
}

echo "=============================="
echo "1. Triggering manual sync..."
curl -s -X POST $SYNC_URL
echo -e "\nSync triggered."

echo "=============================="
echo "2. Waiting 3 seconds for sync to complete..."
sleep 3

echo "=============================="
echo "3. Listing latest 5 alerts..."
curl -s "$ALERTS_URL?limit=5" | pretty_json

echo "=============================="
echo "4. Checking service health..."
curl -s $HEALTH_URL | pretty_json

echo "=============================="
echo "Test completed!"
