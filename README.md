# Solo Travellers Platform 🌍

A trip-planning platform for solo travellers: generate day-by-day itineraries with a **locally run AI model**, refine them by hand, keep hotel and restaurant reservations alongside the plan, see everything on a map, and browse destinations for inspiration. Everything runs on your own machine with Docker; no paid APIs are needed.

For what is done, what is partial and what is still open, see **[FEATURES.md](FEATURES.md)**.

## What you can do

- **Sign up and sign in** (JWT sessions; a welcome email is sent over SMTP)
- **Plan a trip with AI**: pick a destination, dates, budget, style and interests; Ollama drafts a day-by-day itinerary with times, costs and tips, which you can regenerate or save
- **Plan a trip by hand**: title, dates, budget, plus routes, stays, restaurants and activities
- **Manage trips**: list and filter trips, open a trip, edit its details, add or remove itinerary items per day, mark it completed, cancel or reopen it, delete it
- **Track reservations**: record hotel stays and restaurant tables (with confirmation numbers) against a trip; the budget panel adds them up
- **Maps**: trip destinations and itinerary stops are geocoded through OpenStreetMap and shown on Leaflet maps (trip page, trips list, profile, planner)
- **AI travel assistant**: a chat panel on every signed-in page
- **Discover**: browse and filter destinations, then "Plan a trip" pre-fills the planner
- **Profile**: bio, home base, photo, travel style, budget and interests; change password

## Architecture

```
Browser ──> frontend (nginx, :4200) ──/api/──> gateway-service (:8080) ── JWT check, sets X-User-ID
                                                    │
                 ┌──────────────┬───────────────────┼───────────────────┬──────────────────┐
                 ▼              ▼                   ▼                   ▼                  ▼
           user-service   trip-service       booking-service       ai-service      OpenStreetMap
             (:8081)        (:8082)             (:8083)          (:8084, Flask)    Nominatim (geocoding,
                 │              │                   │                   │           via the gateway)
                 └──────────────┴──────── MongoDB ──┴───────────────────┤
                                                                      Ollama (:11434)
```

- The **gateway** is the only public API. It validates the JWT and reverse-proxies to the services, which trust the `X-User-ID` header it sets (their ports are bound to localhost only).
- The **frontend** is served by nginx, which also proxies `/api/` to the gateway, so the production build works on any host without CORS. During `ng serve` the app calls the gateway directly on :8080.
- **RabbitMQ** is not on the request path; only the queue monitor (`rabbitmq-service`) and the AI service's optional `ai_queue` consumer use it.
- **MailHog** catches outgoing email locally (http://localhost:8025) unless real SMTP settings are configured.

## Quick start

Prerequisites: Docker Desktop (or Docker Engine with Compose v2). Give Docker at least 6 GB of memory; see [AI model](#ai-model) for the larger model.

```bash
git clone <repository-url>
cd soloTravellers
./scripts/init.sh
```

`init.sh` creates `.env` with a random `JWT_SECRET`, builds the images, starts the core stack, pulls the AI model and checks that the gateway, services and MongoDB answer. Then open **http://localhost:4200** and create an account.

| URL | What |
|-----|------|
| http://localhost:4200 | The app |
| http://localhost:8080/health | API gateway |
| http://localhost:8025 | MailHog (captured emails) |
| http://localhost:8086 | Mongo Express (admin / pass) |
| http://localhost:15672 | RabbitMQ management (guest / guest) |

```bash
./scripts/health-check.sh      # check every service
./scripts/e2e-test.sh          # end-to-end API test against the running stack
docker compose logs -f <svc>   # follow a service's logs
docker compose down            # stop (add -v to also delete data)
```

### AI model

The AI service uses the Ollama model named by `OLLAMA_MODEL` in `.env`:

- `llama3.2:3b` (default, ~2 GB) runs inside Docker Desktop's default memory.
- `llama3.1:8b` writes better itineraries but needs about 6 GB free inside Docker. Raise Docker Desktop's memory to 10 GB or more (Settings → Resources), set `OLLAMA_MODEL=llama3.1:8b` and `OLLAMA_MEMORY_LIMIT=8g`, then run `./scripts/setup-ollama.sh` and `docker compose up -d ollama ai-service`.

The Ollama container is capped at `OLLAMA_MEMORY_LIMIT` (default 4 GB) so an oversized model fails on its own instead of exhausting Docker's VM and stopping every service.

On CPU, expect roughly 1-2 tokens/second: a single day's itinerary can take several minutes, and longer trips take proportionally longer. The chat panel and itinerary generation use separate timeouts sized for this (see the AI service's `README.md`), so a slow answer still completes rather than erroring out — but plan demos around the wait. If the model can't run at all (not pulled, not enough memory), the API answers 503 and the app says so immediately.

### Email

`.env.example` points SMTP at Brevo. Fill in `SMTP_USERNAME`/`SMTP_PASSWORD` to send real email, or set `SMTP_HOST=mailhog` and `SMTP_PORT=1025` to catch mail locally. Leaving `SMTP_HOST` empty only logs emails. A failed email never blocks registration.

### Optional extras

Overpass, OpenRouteService, Open WebUI and an OpenTripMap proxy are defined behind a compose profile. Nothing in the app calls them yet, and they are large:

```bash
docker compose --profile extras up -d     # or: ./scripts/init.sh --full
```

## Development

```bash
# Backend (Go 1.24+)
cd backend
go build ./...
go test ./...

# AI service tests (inside its image; no model needed)
cd backend/microservices/ai-service
tar cf - app tests run.py | docker compose -f ../../../docker-compose.yml run --rm -T --no-deps \
  --entrypoint sh ai-service -c 'mkdir -p /t && cd /t && tar xf - && python -m unittest discover -s tests'

# Frontend (Node 18/20 LTS)
cd frontend
npm ci --legacy-peer-deps
npm start            # http://localhost:4200, talks to the gateway on :8080
npm run build        # production build (uses same-origin /api)
```

After changing a service, rebuild and restart it: `docker compose up -d --build <service>`.

## API

All routes are under `/api/v1` on the gateway and need `Authorization: Bearer <jwt>` unless marked public. Errors are JSON: `{"error": "..."}`.

| Area | Endpoints |
|------|-----------|
| Auth (public) | `POST /users/register`, `POST /users/login` |
| Profile | `GET/PUT/DELETE /users/profile`, `PUT /users/password`, `GET /users/search` |
| Trips | `GET/POST /trips`, `GET/PUT/DELETE /trips/:id`, `POST /trips/:id/itinerary`, `DELETE /trips/:id/itinerary/:itemId`, `GET /trips/search?query=`, `GET /trips/stats`. `POST /trips` accepts an `itinerary` array to save a whole plan at once. |
| Discover (public) | `GET /discover/destinations`, `POST /discover/search`, `GET /discover/places/:city` |
| Reservations | `POST /bookings/hotels`, `POST /bookings/restaurants`, `GET /bookings`, `GET /bookings/trip/:tripId`, `GET /bookings/:id`, `POST /bookings/:id/confirm`, `DELETE /bookings/:id` (marks cancelled), `GET /bookings/stats` |
| AI | `POST /ai/chat`, `POST /ai/generate-itinerary`, `POST /ai/get-recommendations` |
| Map | `GET /map/config` (public), `GET /map/geocode?q=` |

## Configuration

Everything is in `.env` (see `.env.example`). The ones you are most likely to change:

| Variable | Purpose |
|----------|---------|
| `JWT_SECRET` | Signs sessions; 16+ characters. Generated by `init.sh`. |
| `CORS_ALLOWED_ORIGINS` | Origins allowed to call the gateway directly (only needed for `ng serve` or a separately hosted frontend). |
| `OLLAMA_MODEL` | AI model, see above. |
| `SMTP_*` | Outgoing email. |
| `GEOCODER_URL` | Nominatim server for geocoding (default: the public OpenStreetMap one, max 1 request/second, cached). |
| `GIN_MODE` | Set to `release` in production. |

## Security notes

- Passwords are hashed with bcrypt (8 characters minimum); sessions are JWTs valid for 24 hours, stored in `localStorage`.
- Only the gateway should be reachable from the network; the services trust its `X-User-ID` header.
- Not yet done: token refresh/revocation, login rate limiting, HTTPS termination (put a TLS proxy in front of port 4200 in production). See FEATURES.md.

## Troubleshooting

- **AI says the model is unavailable**: `docker compose logs ai-service`. "requires more system memory" means the model doesn't fit Docker's memory (switch to `llama3.2:3b` or give Docker more RAM). "model not found" means it isn't pulled: `./scripts/setup-ollama.sh`.
- **Maps show no pins**: geocoding goes through the gateway to OpenStreetMap Nominatim and needs internet access; check `docker compose logs gateway-service`.
- **No welcome email**: check the `SMTP_*` settings and `docker compose logs user-service`.
- **A service keeps restarting**: `docker compose ps` and `docker compose logs <service>`; MongoDB must be healthy first.

## License

No license has been chosen yet.
