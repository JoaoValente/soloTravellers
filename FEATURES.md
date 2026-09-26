# Feature Tracker

Status of every feature in the Solo Travellers platform, based on a code audit (last updated 2026-09-26).
Keep this file up to date as work lands.

**Legend:** ✅ implemented and wired end to end · 🟡 partial, mocked, or not wired up · ❌ missing

## Summary

The UI, the gateway routes, the per-service business logic and the AI/Ollama client all exist, but the pieces are **not connected to each other**. The gateway answers most requests with mock data or "request sent" acknowledgements, and the message formats it publishes don't match what the services consume. See [Blocking issues](#blocking-issues) before adding features.

## Blocking issues

These stop the platform from working as a real system and should be fixed before new features.

| # | Issue | Where |
|---|-------|-------|
| 1 | **Message contract mismatch.** The gateway publishes `{type, payload}` with types such as `user_register` and `booking_create_hotel`. User, trip and booking services read `{action, data}` with actions such as `create_user` and `create_booking`. Only the AI service tolerates the gateway's wrapper. | `backend/shared/rabbitmq/client.go`, `gateway-service/api/controllers/*`, `*-service/api/cmd/main.go` |
| 2 | **No response path.** Every gateway call is fire-and-forget over RabbitMQ and returns "request sent". Nothing returns data (no RPC, `reply_to`, or direct HTTP call), so login, profile and booking reads can't return results. | gateway controllers |
| 3 | **Business logic isn't used.** Each service's `api/services` and `api/controllers` packages are not imported by its `cmd/main.go`, which re-implements a smaller version inline. | `user-service`, `trip-service`, `booking-service` |
| 4 | **Two packages don't compile.** `go build ./...` fails on `user-service/api/services` (`db.Database` is unexported) and `booking-service/api/controller` (`models.Booking` undefined). `booking-service` also has a duplicate `controller/` and `controllers/`. | `backend/microservices` |
| 5 | **Authentication isn't enforced.** No JWT is issued or validated anywhere. The gateway trusts an `X-User-ID` header from the client, and `JWT_SECRET` is never read. | gateway |
| 6 | **Frontend hides backend failures.** Auth and most data services fall back to mock data on any HTTP error, so the app looks like it works when the backend is down or broken. | `frontend/src/app/services/*` |
| 7 | **Docker/config drift.** `config/ors/` was deleted but is still mounted by `docker-compose.yml`, and ORS has no `.pbf` source file. `map-service` is missing from compose, and its Dockerfile copies a `.env` that isn't in the repo. `health-check.sh` and the README list different ports from compose. | `docker-compose.yml`, `scripts/`, `README.md` |

## Frontend (Angular 19)

| Feature | Status | Notes |
|---------|:------:|-------|
| Routing: home, dashboard, trips, discover, profile | ✅ | No route guards |
| Home / landing page | ✅ | |
| Dashboard page | 🟡 | Cards use hardcoded mock data; falls back to mock user |
| Trips page | 🟡 | Stub (12-line component, 3-line template) |
| Trip planner (AI itinerary form + results) | 🟡 | UI complete; falls back to `getMockTripPlan` when the request fails. `trip-planner-backup.component.html` is a leftover |
| Discover destinations | 🟡 | UI complete; falls back to mock destinations |
| Profile page | 🟡 | UI complete; falls back to mock user and mock trips |
| Interactive map (Leaflet) | 🟡 | Renders; falls back to mock map data; "countries visited" is hardcoded |
| API service layer (auth, user, trip, booking, ai, map, image) | ✅ | Typed HTTP clients for all gateway routes |
| Login / register UI | ❌ | `AuthService` has the calls but no login or register form in the app shell |
| Auth token on requests / HTTP interceptor | ❌ | Each service builds its own headers |
| Route guards | ❌ | |
| Trips CRUD UI | ❌ | Service methods exist, no screens |
| Booking UI (hotels, restaurants) | ❌ | `BookingService` only |
| AI chat UI | ❌ | `AIService.chat` only; README lists it as a feature |
| Social: connect with other travellers | ❌ | Advertised in README, nothing built |
| Unit tests | 🟡 | Default `*.spec.ts` scaffolds only |
| Google Maps integration | ❌ | Packages installed, Leaflet is used instead |

## Gateway service (Go, :8080)

| Feature | Status | Notes |
|---------|:------:|-------|
| `/health` | ✅ | |
| CORS | 🟡 | Wildcard `*`; `CORS_ALLOWED_ORIGINS` is ignored |
| User routes (register, login, profile get/update/delete) | 🟡 | Validates input and publishes to `user_queue`, but see blocking issues 1 and 2; passwords are sent through the queue in plain text |
| Booking routes (hotel, restaurant, list, get, cancel) | 🟡 | Publishes to `booking_queue`; same issues |
| Trip routes (CRUD, itinerary items) | 🟡 | Hardcoded mock responses; nothing is published. Update, delete and itinerary handlers return "success" without doing anything |
| Discovery routes (destinations, places, search) | 🟡 | Hardcoded mock responses |
| AI routes (chat, itinerary, recommendations, route info) | 🟡 | Mock responses; nothing is sent to the AI service |
| Map routes | 🟡 | Inline mock JSON; not proxied to map-service |
| JWT authentication middleware | ❌ | |
| Rate limiting | ❌ | Listed as planned in README |
| HTTPS | ❌ | Listed as planned in README |

## User service (Go, :8081)

| Feature | Status | Notes |
|---------|:------:|-------|
| `/health` | ✅ | |
| Queue consumer (create, get, update, delete, list) | 🟡 | Runs and writes to MongoDB, but results are only logged and no password is stored |
| Registration, login, bcrypt hashing, profile, search, password change | 🟡 | Written in `api/services/user_service.go`; not compiled or used (issues 3 and 4) |
| JWT issuing | ❌ | |
| Email verification / password reset | ❌ | |

## Trip service (Go, :8082)

| Feature | Status | Notes |
|---------|:------:|-------|
| `/health` | ✅ | |
| Queue consumer (create, get, update, delete, list, search, join, leave) | 🟡 | Persists to MongoDB; results only logged |
| Rich trip model and service layer | 🟡 | `api/models`, `api/services`, `api/controllers` exist but are unused |
| Itinerary items, trip sharing / join | 🟡 | Partly in the consumer; not reachable from the gateway |

## Booking service (Go, :8083)

| Feature | Status | Notes |
|---------|:------:|-------|
| `/health` | ✅ | |
| Booking CRUD and stats (MongoDB) | 🟡 | Consumer and service layer exist; service layer unused |
| Hotel / restaurant / activity search | 🟡 | Returns "Sample Hotel" / "Sample Restaurant" |
| OpenTripMap integration (hotels, POIs) | ❌ | The `opentripmap` container is an nginx proxy to the commercial API and needs an API key |
| Overpass integration (restaurants) | ❌ | Container runs (Monaco extract only); never called |
| Payments | ❌ | |

## AI service (Python/Flask + Ollama, :8084)

| Feature | Status | Notes |
|---------|:------:|-------|
| `/health`, `/chat` | ✅ | `/chat` calls Ollama directly |
| Ollama client (chat, itinerary, recommendations, reasoning) | ✅ | Default model `llama3.1:8b` |
| Queue consumer for `ai_queue` | 🟡 | Works, but results are saved to MongoDB and never returned to the caller |
| Save chat history, trip suggestions and recommendations | ✅ | |
| Preference analysis, trip optimisation | 🟡 | Handlers exist; `optimize_trip_itinerary` is thin |
| OpenRouteService routing | ❌ | Configured in compose, not called |
| Streaming responses | ❌ | |
| `openai_client.py` | 🟡 | Legacy leftover; only `test_service.py` uses it |
| Tests | 🟡 | `test_service.py` and `test_ollama_service.py` are manual scripts, not a test suite |

## Map service (Go, :8085 default)

| Feature | Status | Notes |
|---------|:------:|-------|
| Map config, geocoding (Nominatim), trip map data, user overview | 🟡 | Code exists with hardcoded Paris/Tokyo/New York trips |
| Docker Compose entry | ❌ | Not in `docker-compose.yml`; port clashes with rabbitmq-service (also 8085) |
| Gateway proxy | ❌ | |

## RabbitMQ service (Go, :8085)

| Feature | Status | Notes |
|---------|:------:|-------|
| `/health`, `/queues`, `/metrics`, purge queue | ✅ | Queue monitoring |

## Infrastructure and tooling

| Feature | Status | Notes |
|---------|:------:|-------|
| Docker Compose stack (MongoDB, RabbitMQ, Mongo Express, Ollama, Open WebUI, Overpass, ORS, all services) | 🟡 | See blocking issue 7 |
| Per-service Dockerfiles | ✅ | Multi-stage builds |
| `.env.example` | ✅ | |
| Project init script (`scripts/init.sh`) | ✅ | |
| Health check script (`scripts/health-check.sh`) | 🟡 | Wrong OpenTripMap and ORS ports; expects a container prefix |
| Ollama model setup (`scripts/setup-ollama.sh`) | 🟡 | Hardcodes container name `solo-travellers-ollama-1`; `init.sh` covers this |
| CI/CD | ❌ | |
| Go / integration tests | ❌ | No `_test.go` files; README references a missing `docker-compose.test.yml` |
| Production compose and secrets handling | ❌ | README references a missing `docker-compose.prod.yml` |
| LICENSE file | ❌ | README links to one that doesn't exist |
| Docs referenced by README (`SELF_HOSTED_APIS.md`, `BACKEND_MIGRATION.md`) | ❌ | Deleted in commit `b613b38` |

## Suggested order of work

1. Fix the two compile errors and delete the duplicate `booking-service/api/controller`.
2. Pick one message contract and one way to return results (RabbitMQ RPC with `reply_to`, or direct HTTP from the gateway to each service), then apply it across the services.
3. Make each `cmd/main.go` use its own `services` package, and remove the inline duplicates.
4. Issue and validate JWTs in the gateway; stop trusting `X-User-ID`.
5. Replace the gateway mocks for trips, discovery and AI with real calls.
6. Remove the frontend mock fallbacks (or gate them behind a dev flag); add login and register screens, an HTTP interceptor and route guards.
7. Build the missing UI: trips CRUD, bookings, AI chat.
8. Fix the Docker/config drift and add `map-service` to compose.
9. Add tests and CI.
