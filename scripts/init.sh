#!/usr/bin/env bash
#
# Initialise the whole Solo Travellers project: check prerequisites, create .env,
# build and start the Docker stack, and pull the Ollama model.
#
# Usage: ./scripts/init.sh [--minimal] [--skip-models] [--env-only] [--help]

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

# Models pulled into Ollama; override with OLLAMA_MODELS="llama3.1:8b mistral:7b"
OLLAMA_MODELS="${OLLAMA_MODELS:-llama3.1:8b}"

# --minimal starts only what the app needs. Overpass and OpenRouteService are large
# and not called by any service yet; OpenRouteService also has no map data configured.
INFRA_SERVICES=(mongodb rabbitmq)
APP_SERVICES=(gateway-service user-service trip-service booking-service ai-service rabbitmq-service frontend ollama mongo-express)

MINIMAL=false
SKIP_MODELS=false
ENV_ONLY=false

usage() {
    cat <<'EOF'
Usage: ./scripts/init.sh [options]

Options:
  --minimal       Start only the core stack (skips Overpass, OpenRouteService,
                  the OpenTripMap proxy and Open WebUI)
  --skip-models   Do not pull Ollama models
  --env-only      Only create .env, then exit
  -h, --help      Show this help

Environment:
  OLLAMA_MODELS   Space-separated models to pull (default: "llama3.1:8b")
EOF
}

for arg in "$@"; do
    case "$arg" in
        --minimal) MINIMAL=true ;;
        --skip-models) SKIP_MODELS=true ;;
        --env-only) ENV_ONLY=true ;;
        -h|--help) usage; exit 0 ;;
        *) echo "Unknown option: $arg" >&2; usage >&2; exit 1 ;;
    esac
done

log()  { printf '\n==> %s\n' "$*"; }
warn() { printf 'WARNING: %s\n' "$*" >&2; }
die()  { printf 'ERROR: %s\n' "$*" >&2; exit 1; }

# Portable in-place sed (BSD sed on macOS needs a backup suffix)
replace_in_file() {
    local pattern=$1 file=$2
    sed -i.bak "$pattern" "$file" && rm -f "$file.bak"
}

generate_secret() {
    if command -v openssl >/dev/null 2>&1; then
        openssl rand -hex 32
    else
        LC_ALL=C tr -dc 'a-f0-9' </dev/urandom | head -c 64
    fi
}

setup_env() {
    log "Setting up .env"
    if [[ -f .env ]]; then
        echo ".env already exists, leaving it untouched"
        return
    fi
    [[ -f .env.example ]] || die ".env.example not found"
    cp .env.example .env
    replace_in_file "s|^JWT_SECRET=.*|JWT_SECRET=$(generate_secret)|" .env
    echo "Created .env with a freshly generated JWT_SECRET"
}

check_prerequisites() {
    log "Checking prerequisites"
    command -v docker >/dev/null 2>&1 || die "Docker is not installed. See https://docs.docker.com/get-docker/"
    docker compose version >/dev/null 2>&1 || die "Docker Compose v2 is required ('docker compose')"
    docker info >/dev/null 2>&1 || die "Docker daemon is not running. Start Docker Desktop (or the docker service) and retry."
    echo "Docker and Docker Compose are ready"

    # Only needed to run services outside Docker; the stack itself builds inside containers.
    command -v go >/dev/null 2>&1   || warn "Go not found: only needed to run backend services outside Docker (Go 1.24+)"
    command -v node >/dev/null 2>&1 || warn "Node.js not found: only needed to run the frontend outside Docker (Node 18+)"
}

start_stack() {
    if $MINIMAL; then
        log "Starting core stack (--minimal)"
        # Wait for the healthchecked infra first, then start the apps without re-resolving
        # depends_on (which would pull in Overpass and OpenRouteService).
        docker compose up -d --build --wait "${INFRA_SERVICES[@]}"
        docker compose up -d --build --no-deps "${APP_SERVICES[@]}"
    else
        log "Starting full stack (first run downloads several GB of images and map data)"
        docker compose up -d --build
    fi
}

pull_models() {
    $SKIP_MODELS && { echo "Skipping Ollama models (--skip-models)"; return; }

    log "Pulling Ollama models: $OLLAMA_MODELS"
    local tries=0
    until docker compose exec -T ollama ollama list >/dev/null 2>&1; do
        tries=$((tries + 1))
        [[ $tries -le 30 ]] || die "Ollama did not become ready. Check: docker compose logs ollama"
        echo "Waiting for Ollama... ($tries/30)"
        sleep 2
    done

    local model
    for model in $OLLAMA_MODELS; do
        echo "Pulling $model (this can take a while)"
        docker compose exec -T ollama ollama pull "$model"
    done
}

wait_for_gateway() {
    log "Waiting for the gateway"
    local port
    port="$(grep -E '^GATEWAY_PORT=' .env 2>/dev/null | cut -d= -f2 || true)"
    port="${port:-8080}"

    local tries=0
    until curl -fsS "http://localhost:${port}/health" >/dev/null 2>&1; do
        tries=$((tries + 1))
        if [[ $tries -gt 30 ]]; then
            warn "Gateway not healthy yet. Check: docker compose logs gateway-service"
            return
        fi
        sleep 2
    done
    echo "Gateway is healthy"
}

print_summary() {
    log "Solo Travellers is up"
    cat <<'EOF'
  Frontend:            http://localhost:4200
  API gateway:         http://localhost:8080  (health: /health)
  RabbitMQ management: http://localhost:15672 (guest / guest)
  Mongo Express:       http://localhost:8086  (admin / pass)
  Ollama API:          http://localhost:11434

Next steps:
  ./scripts/health-check.sh      check every service
  docker compose logs -f         follow logs
  docker compose down            stop the stack (add -v to also delete data)

Feature status and known issues: FEATURES.md
EOF
}

setup_env
$ENV_ONLY && exit 0
check_prerequisites
start_stack
pull_models
wait_for_gateway
print_summary
