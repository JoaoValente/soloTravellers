# Docker Compose Setup Guide

This guide covers the Docker Compose setup for the Solo Travellers platform with self-hosted APIs.

## Fixed Docker Image Issues

The original Docker Compose file had several incorrect image names that don't exist in public registries. Here are the fixes applied:

### Image Corrections

| Service | Old Image | New Image | Notes |
|---------|-----------|-----------|-------|
| OpenTripMap | `opentripmap/opentripmap:latest` | `nginx:alpine` | Nginx proxy to public OpenTripMap API |
| Overpass API | `wiktorn/overpass-api:latest` | `diegoami/overpass-api:latest` | Maintained community image |
| OpenRouteService | `openrouteservice/openrouteservice:latest` | `openrouteservice/ors-app:latest` | Official ORS application image |
| Ollama Web UI | `ghcr.io/ollama-webui/ollama-webui:main` | `ghcr.io/open-webui/open-webui:main` | Updated to Open WebUI project |

### Port Changes

- OpenRouteService: Port 8080 → 8090 (external) to avoid conflicts with Gateway Service
- MongoDB Express: Port 8081 → 8086 (external) to avoid conflicts with User Service

## Quick Start

1. **Start infrastructure services first**:
   ```bash
   docker-compose up -d mongodb rabbitmq
   ```

2. **Start self-hosted APIs**:
   ```bash
   docker-compose up -d opentripmap overpass openrouteservice ollama ollama-webui
   ```

3. **Start backend services**:
   ```bash
   docker-compose up -d gateway-service user-service trip-service booking-service ai-service rabbitmq-service
   ```

4. **Start frontend and admin interfaces**:
   ```bash
   docker-compose up -d frontend mongo-express
   ```

5. **Setup Ollama models**:
   ```bash
   ./setup-ollama.sh
   ```

## Service URLs

### Self-Hosted APIs
- **OpenTripMap**: http://localhost:5000 (nginx proxy to api.opentripmap.com)
- **Overpass API**: http://localhost:12345
- **OpenRouteService**: http://localhost:8090
- **Ollama API**: http://localhost:11434
- **Ollama Web UI**: http://localhost:3000

### Application Services
- **Frontend**: http://localhost:4200
- **API Gateway**: http://localhost:8080
- **MongoDB Express**: http://localhost:8086
- **RabbitMQ Management**: http://localhost:15672

### Backend Microservices
- **User Service**: http://localhost:8081
- **Trip Service**: http://localhost:8082
- **Booking Service**: http://localhost:8083
- **AI Service**: http://localhost:8084
- **RabbitMQ Service**: http://localhost:8085

## Configuration Files Created

1. **`config/nginx/opentripmap.conf`**: Nginx proxy configuration for OpenTripMap API
2. **`config/ors/ors-config.yml`**: OpenRouteService configuration (basic setup)
3. **`setup-ollama.sh`**: Automated script for downloading Ollama models

## Troubleshooting

### Services Not Starting

```bash
# Check service status
docker-compose ps

# View logs for specific service
docker-compose logs [service-name]

# Restart a service
docker-compose restart [service-name]
```

### Memory Issues

Some services (especially OpenRouteService and Ollama) require significant memory:

- **Minimum**: 8GB RAM
- **Recommended**: 16GB RAM
- **OpenRouteService**: Can take 15-30 minutes on first startup to build routing graphs

### Storage Requirements

- **Base setup**: ~5GB
- **With OSM data**: ~15-20GB
- **With LLM models**: ~25-30GB
- **Full deployment**: ~50GB+

### Common Errors

1. **"pull access denied"**: Fixed by using correct public image names
2. **Port conflicts**: Resolved by updating port mappings
3. **Out of memory**: Increase Docker memory allocation to 8GB+
4. **Volume permissions**: Some containers may need proper permissions on mounted volumes

## Notes

- **OpenTripMap**: Uses nginx proxy to the public API (no database needed)
- **OpenRouteService**: Downloads and processes OSM data on first startup
- **Overpass API**: Requires significant storage for OSM data
- **Ollama**: Models need to be downloaded after service starts

## Environment Variables

Key variables in `.env`:

```env
# Service URLs (internal Docker network)
OPENTRIPMAP_URL=http://opentripmap:5000
OVERPASS_URL=http://overpass:80/api/interpreter
OPENROUTESERVICE_URL=http://openrouteservice:8080
OLLAMA_URL=http://ollama:11434
```

External access uses the port mappings defined in docker-compose.yml.
