#!/usr/bin/env bash
#
# Initialise the whole Solo Travellers project: check prerequisites, create .env,
# build and start the Docker stack, pull the Ollama model, and verify it all works.
#
# Usage: ./scripts/init.sh [--full] [--skip-models] [--env-only] [--help]

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

# Models pulled into Ollama: the one the AI service uses (OLLAMA_MODEL in .env).
# Override with OLLAMA_MODELS="llama3.2:3b llama3.1:8b"
env_model="$(grep -E '^OLLAMA_MODEL=' "$ROOT_DIR/.env" 2>/dev/null | cut -d= -f2 || true)"
OLLAMA_MODELS="${OLLAMA_MODELS:-${env_model:-llama3.2:3b}}"

# By default only what the app needs is started. Overpass, OpenRouteService and Open WebUI
# are large, no service calls them yet, and OpenRouteService has no map data configured,
# so they are opt-in with --full.
INFRA_SERVICES=(mongodb rabbitmq)
BUILD_SERVICES=(gateway-service user-service trip-service booking-service ai-service rabbitmq-service frontend)
APP_SERVICES=("${BUILD_SERVICES[@]}" ollama mongo-express mailhog)

# Docker Desktop's VM is often only a few GB, and building every image at once (five Go
# compiles, npm and pip) can exhaust it: builds get OOM-killed, or worse, take running
# databases down with them. Build a couple at a time instead. COMPOSE_BAKE=false makes
# compose use its own builder, which honours the parallel limit.
export COMPOSE_BAKE="${COMPOSE_BAKE:-false}"
export COMPOSE_PARALLEL_LIMIT="${COMPOSE_PARALLEL_LIMIT:-2}"

OLLAMA_PULL_LOG=""
OLLAMA_PULL_PID=""

FULL=false
SKIP_MODELS=false
ENV_ONLY=false

usage() {
    cat <<'EOF'
Usage: ./scripts/init.sh [options]

Options:
  --full          Also start Overpass, OpenRouteService, Open WebUI and the
                  OpenTripMap proxy (large downloads; nothing uses them yet, and
                  OpenRouteService has no map data configured)
  --skip-models   Do not pull Ollama models
  --env-only      Only create .env, then exit
  -h, --help      Show this help

Environment:
  OLLAMA_MODELS   Space-separated models to pull (default: OLLAMA_MODEL from .env, else "llama3.2:3b")
EOF
}

for arg in "$@"; do
    case "$arg" in
        --full) FULL=true ;;
        --minimal) ;; # the default now; accepted for old scripts
        --skip-models) SKIP_MODELS=true ;;
        --env-only) ENV_ONLY=true ;;
        -h|--help) usage; exit 0 ;;
        *) echo "Unknown option: $arg" >&2; usage >&2; exit 1 ;;
    esac
done

START_TIME=$SECONDS
log()  { printf '\n==> %s (+%ss)\n' "$*" "$((SECONDS - START_TIME))"; }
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

# Building first, before anything is running, keeps a memory-hungry build from
# OOM-killing MongoDB or Ollama.
build_images() {
    log "Building images"
    if $FULL; then
        docker compose --profile extras build
    else
        docker compose build "${BUILD_SERVICES[@]}"
    fi
}

start_stack() {
    if $FULL; then
        log "Starting full stack (first run downloads several GB of images and map data)"
        docker compose --profile extras up -d
    else
        log "Starting core stack"
        # The extras are behind a compose profile, so a plain `up` starts only the core.
        docker compose up -d --wait "${INFRA_SERVICES[@]}"
        docker compose up -d
    fi
}

# The model download is network-bound and the image build is CPU-bound, so run them
# side by side: start Ollama now, pull in the background, collect the result at the end.
start_model_pull() {
    $SKIP_MODELS && return 0

    log "Starting Ollama and pulling models in the background: $OLLAMA_MODELS"
    docker compose up -d ollama

    OLLAMA_PULL_LOG="$(mktemp -t init-ollama.XXXXXX)"
    (
        tries=0
        until docker compose exec -T ollama ollama list >/dev/null 2>&1; do
            tries=$((tries + 1))
            [[ $tries -le 30 ]] || { echo "Ollama did not become ready. Check: docker compose logs ollama"; exit 1; }
            sleep 2
        done
        for model in $OLLAMA_MODELS; do
            # Skip the registry round trip when the model is already downloaded.
            if docker compose exec -T ollama ollama list | awk 'NR>1 {print $1}' | grep -qx "$model"; then
                echo "$model already downloaded"
            else
                echo "Pulling $model"
                docker compose exec -T ollama ollama pull "$model"
            fi
        done
    ) >"$OLLAMA_PULL_LOG" 2>&1 &
    OLLAMA_PULL_PID=$!
}

finish_model_pull() {
    [[ -n "$OLLAMA_PULL_PID" ]] || return 0

    log "Waiting for the model download"
    if wait "$OLLAMA_PULL_PID"; then
        tail -n 3 "$OLLAMA_PULL_LOG"
    else
        cat "$OLLAMA_PULL_LOG" >&2
        warn "Model download failed; AI features will return 503 until it succeeds (rerun ./scripts/init.sh)"
    fi
    rm -f "$OLLAMA_PULL_LOG"
}

# Prove the stack works rather than assuming it: the gateway answering /health says
# nothing about MongoDB or the services behind it. Two public gateway calls exercise
# gateway -> trip-service -> MongoDB and gateway -> user-service -> MongoDB, and any
# container that already exited is reported.
verify_stack() {
    log "Verifying the stack"
    local port
    port="$(grep -E '^GATEWAY_PORT=' .env 2>/dev/null | cut -d= -f2 || true)"
    local api="http://localhost:${port:-8080}/api/v1"

    local tries=0 discover login
    while :; do
        discover="$(curl -s -o /dev/null -w '%{http_code}' "$api/discover/destinations" || true)"
        login="$(curl -s -o /dev/null -w '%{http_code}' -X POST "$api/users/login" \
            -H 'Content-Type: application/json' -d '{"email":"check@example.com","password":"check"}' || true)"
        [[ "$discover" == 200 && "$login" == 401 ]] && break
        tries=$((tries + 1))
        [[ $tries -le 30 ]] || break
        sleep 2
    done

    # A crashed core service is fatal; a crashed optional extra (--full) is only a warning.
    local core_exited="" optional_exited="" service
    for service in $(docker compose ps -a --status exited --status dead --format '{{.Service}}'); do
        if [[ " ${INFRA_SERVICES[*]} ${APP_SERVICES[*]} " == *" $service "* ]]; then
            core_exited+="$service "
        else
            optional_exited+="$service "
        fi
    done
    [[ -z "$optional_exited" ]] || warn "Optional services not running: $optional_exited(see: docker compose logs <service>)"

    if [[ "$discover" == 200 && "$login" == 401 && -z "$core_exited" ]]; then
        echo "Gateway, trip service, user service and MongoDB are working"
        return 0
    fi

    [[ -z "$core_exited" ]] || warn "Not running: $core_exited(see: docker compose logs <service>)"
    [[ "$discover" == 200 ]] || warn "GET /discover/destinations returned $discover (expected 200: gateway, trip service, MongoDB)"
    [[ "$login" == 401 ]] || warn "POST /users/login returned $login (expected 401: gateway, user service, MongoDB)"
    die "The stack did not come up cleanly"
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
start_model_pull
build_images
start_stack
finish_model_pull
verify_stack
print_summary
