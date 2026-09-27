#!/usr/bin/env bash
#
# Pull Ollama models into the compose stack's Ollama container.
# ./scripts/init.sh already does this; use this script to add models later.
#
# Usage: ./scripts/setup-ollama.sh [model ...]   (default: OLLAMA_MODEL from .env, else llama3.2:3b)

set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")/.."

models=("$@")
if [[ ${#models[@]} -eq 0 ]]; then
    env_model="$(grep -E '^OLLAMA_MODEL=' .env 2>/dev/null | cut -d= -f2 || true)"
    models=("${env_model:-llama3.2:3b}")
fi

docker compose up -d ollama

echo "Waiting for Ollama..."
tries=0
until docker compose exec -T ollama ollama list >/dev/null 2>&1; do
    tries=$((tries + 1))
    [[ $tries -le 30 ]] || { echo "Ollama did not become ready. Check: docker compose logs ollama" >&2; exit 1; }
    sleep 2
done

for model in "${models[@]}"; do
    echo "Pulling $model"
    docker compose exec -T ollama ollama pull "$model"
done

echo "Done. Ollama API: http://localhost:11434"
