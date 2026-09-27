#!/usr/bin/env bash
#
# Check that every Solo Travellers service is up. Ports match docker-compose.yml
# and .env. Optional extras (--profile extras) are only reported, never fatal.
#
# Usage: ./scripts/health-check.sh

set -uo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
env_port() { grep -E "^$1=" "$ROOT_DIR/.env" 2>/dev/null | cut -d= -f2 || true; }

FRONTEND_PORT="$(env_port FRONTEND_PORT)";   FRONTEND_PORT="${FRONTEND_PORT:-4200}"
GATEWAY_PORT="$(env_port GATEWAY_PORT)";     GATEWAY_PORT="${GATEWAY_PORT:-8080}"

failures=0

check_http() {
    local name=$1 url=$2 optional=${3:-}
    local code
    code="$(curl -s -o /dev/null -m 5 -w '%{http_code}' "$url" || true)"
    if [[ "$code" =~ ^(2|3) ]]; then
        printf '  %-22s ok (%s)\n' "$name" "$code"
    elif [[ -n "$optional" ]]; then
        printf '  %-22s not running (optional)\n' "$name"
    else
        printf '  %-22s FAILED (%s) %s\n' "$name" "${code:-no answer}" "$url"
        failures=$((failures + 1))
    fi
}

# Basic-auth protected: reachable and asking for credentials counts as up.
check_http_authwall() {
    local name=$1 url=$2
    local code
    code="$(curl -s -o /dev/null -m 5 -w '%{http_code}' "$url" || true)"
    if [[ "$code" =~ ^(2|3)|401 ]]; then
        printf '  %-22s ok (%s)\n' "$name" "$code"
    else
        printf '  %-22s FAILED (%s) %s\n' "$name" "${code:-no answer}" "$url"
        failures=$((failures + 1))
    fi
}

echo "Core services"
check_http "Frontend"          "http://localhost:$FRONTEND_PORT"
check_http "Gateway"           "http://localhost:$GATEWAY_PORT/health"
check_http "User service"      "http://localhost:8081/health"
check_http "Trip service"      "http://localhost:8082/health"
check_http "Booking service"   "http://localhost:8083/health"
check_http "AI service"        "http://localhost:8084/health"
check_http "RabbitMQ service"  "http://localhost:8085/health"
check_http "Ollama"            "http://localhost:11434/api/tags"
check_http "Discover API"      "http://localhost:$GATEWAY_PORT/api/v1/discover/destinations"

echo
echo "Tools"
check_http "RabbitMQ UI"       "http://localhost:15672"
check_http_authwall "Mongo Express" "http://localhost:8086"
check_http "MailHog"           "http://localhost:8025"

echo
echo "Optional extras (docker compose --profile extras up -d)"
check_http "OpenTripMap proxy" "http://localhost:5001"                 optional
check_http "Overpass"          "http://localhost:12345/api/status"     optional
check_http "OpenRouteService"  "http://localhost:8090/ors/v2/health"   optional
check_http "Open WebUI"        "http://localhost:3000"                 optional

echo
echo "Ollama models"
models="$(curl -s -m 5 http://localhost:11434/api/tags | grep -o '"name":"[^"]*"' | cut -d'"' -f4)"
if [[ -n "$models" ]]; then
    echo "$models" | sed 's/^/  /'
else
    echo "  none (AI features return 503 until a model is pulled: ./scripts/init.sh)"
fi

echo
if [[ $failures -eq 0 ]]; then
    echo "All core services are healthy."
else
    echo "$failures core check(s) failed. See: docker compose ps; docker compose logs <service>"
    exit 1
fi
