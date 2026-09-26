# Feature Tracker

Status of every feature in the Solo Travellers platform, based on a code audit (last updated 2026-09-26).
Keep this file up to date as work lands.

**Legend:** ✅ implemented and wired end to end · 🟡 partial, mocked, or not wired up · ❌ missing

## Summary

The request path now works end to end: the Angular app signs users in, the gateway validates the JWT and proxies to the user, trip, booking and AI services over HTTP, and those services use their real service layers against MongoDB. Trips, destination discovery, bookings and AI itineraries return real data.

That path was exercised against a real MongoDB (registration, login, JWT enforcement, trip CRUD and ownership, discovery filters, bookings, CORS, a concurrent-registration race, and itinerary generation against a stubbed Ollama). The core Docker Compose stack has also been built, started and verified through the gateway by `scripts/init.sh`. **Not yet exercised:** `--full` (Overpass, OpenRouteService, Open WebUI), a real chat or itinerary from `llama3.1:8b`, and the UI in a browser (the app builds, but was not clicked through).

What's still mock or missing: the map data, the dashboard cards, hotel/restaurant search results, external travel APIs, booking UI, AI chat UI, and CI.

## Open issues

| # | Issue | Where |
|---|-------|-------|
| 1 | **Docker/config drift.** `config/ors/` was deleted but is still mounted by `docker-compose.yml`, and OpenRouteService has no `.pbf` source file. `map-service` is missing from compose, and its Dockerfile copies a `.env` that isn't in the repo. `health-check.sh` and the README list different ports from compose, and the README still describes the old RabbitMQ flow. | `docker-compose.yml`, `scripts/`, `README.md` |
| 2 | **Session hardening.** Tokens last 24 hours with no refresh or revocation and are kept in `localStorage`. Minimum password length is 6. There is no rate limiting on login. | `shared/auth`, frontend `AuthService` |
| 3 | **Internal services trust `X-User-ID`.** They are bound to localhost in compose so only the gateway is reachable from the network, but in production they should not be published at all. | `docker-compose.yml` |
| 4 | **RabbitMQ is off the request path.** Only the AI service's `ai_queue` consumer and the `rabbitmq-service` monitor still use it, and nothing publishes to `ai_queue`. Either use it for real async work (emails, notifications) or remove it. | AI service, `rabbitmq-service` |
| 5 | **Map data is still mock.** The gateway's `/map/*` routes return hardcoded Paris/Tokyo/New York data, and the map component falls back to more mock data. | gateway, `map.component.ts` |

Resolved in this round: message-contract mismatch, no response path, unused service layers, compile errors, unenforced authentication, and silent mock fallbacks in the main pages.

## Frontend (Angular 19)

| Feature | Status | Notes |
|---------|:------:|-------|
| Routing: home, login, dashboard, trips, discover, profile | ✅ | Dashboard, trips and profile are behind an auth guard; discover is public |
| Login / register page | ✅ | Registering signs the user in; errors (401, 409, network) show a message |
| JWT HTTP interceptor | ✅ | Adds the token; on 401 logs out and returns to `/login?returnUrl=…` |
| Route guards | ✅ | |
| Navbar with signed-in user and logout | ✅ | |
| API mappers (snake_case and envelopes to UI models) | ✅ | `core/mappers.ts` |
| Home / landing page | ✅ | |
| Discover destinations | ✅ | Real data from the API with category, budget and region filters; shows an error banner on failure |
| Trip planner (AI itinerary) | ✅ | Calls the AI service; shows the server's error (e.g. model unavailable) |
| Trip planner (manual save) | 🟡 | Saves a trip through the API; the planner extras go into `metadata`; nothing displays the saved trip afterwards |
| Profile page | 🟡 | Loads the real profile and trips; no edit form; stats are always 0 (nothing updates them) |
| Dashboard page | 🟡 | Greeting and stats are real; the "upcoming trips" and "travel buddies" cards are hardcoded |
| Trips page | 🟡 | Only hosts the trip planner; no list of saved trips |
| Interactive map (Leaflet) | 🟡 | Renders; data is mock (issue 5) |
| Trips CRUD UI (list, view, edit, delete) | ❌ | `TripService` methods exist |
| Booking UI (hotels, restaurants) | ❌ | `BookingService` still uses request shapes the API doesn't accept; needs rework alongside the UI |
| AI chat UI | ❌ | `AiService.chat` only |
| Social: connect with other travellers | ❌ | Advertised in the README, nothing built |
| Mock fallbacks | 🟡 | Removed from the main pages; sample data is available behind `environment.useMockData` (default off). The map component still falls back to mock data |
| Unit tests | 🟡 | Default `*.spec.ts` scaffolds only; specs type-check, Karma was not run |
| Google Maps integration | ❌ | Packages installed, Leaflet is used instead |

## Gateway service (Go, :8080)

| Feature | Status | Notes |
|---------|:------:|-------|
| `/health` | ✅ | |
| JWT authentication | ✅ | Validates the token, then sets `X-User-ID`; client-supplied `X-User-ID` and `Authorization` never reach the services |
| Reverse proxy to user, trip, booking and AI services | ✅ | Returns 502 JSON when a service is down; upstream CORS headers are stripped |
| CORS | ✅ | Honours `CORS_ALLOWED_ORIGINS`; allows `Content-Type` and `Authorization` |
| Public routes | ✅ | Only register, login and `/discover/*` |
| Fails fast without `JWT_SECRET` | ✅ | Requires 16+ characters |
| Tests | ✅ | Routing, auth gating, header spoofing, path rewriting, proxy behaviour |
| Map routes | 🟡 | Mock data (issue 5); per-user routes require a token |
| Rate limiting | ❌ | Listed as planned in the README |
| HTTPS | ❌ | Listed as planned in the README |

## User service (Go, :8081)

| Feature | Status | Notes |
|---------|:------:|-------|
| `/health` | ✅ | |
| Register / login with bcrypt and JWT | ✅ | Emails are case-insensitive; duplicates give 409; unique indexes prevent races |
| Profile get, update, delete | ✅ | Update supports name, bio, location, avatar and preferences |
| Password change, user search | ✅ | Routes exist (`/users/password`, `/users/search`); no UI |
| User stats (trips, countries, miles) | ❌ | Field exists, never updated |
| Email verification / password reset | ❌ | |
| Token refresh / logout on the server | ❌ | See issue 2 |

## Trip service (Go, :8082)

| Feature | Status | Notes |
|---------|:------:|-------|
| `/health` | ✅ | |
| Trip CRUD, itinerary items, search, stats | ✅ | Ownership enforced; errors map to 400/403/404 |
| Destination discovery (list, search with filters, places by city) | ✅ | Backed by MongoDB, seeded on first start with 12 destinations and 12 places |
| Trip sharing / joining other travellers' trips | ❌ | |
| More destinations and places | ❌ | Seed data is a starter set; there's no admin or import path |

## Booking service (Go, :8083)

| Feature | Status | Notes |
|---------|:------:|-------|
| `/health` | ✅ | |
| Book hotel / restaurant, list, get, confirm, cancel, stats | ✅ | Persisted; ownership enforced |
| Hotel / restaurant search | 🟡 | Returns "Sample Hotel" / "Sample Restaurant" |
| OpenTripMap integration (hotels, POIs) | ❌ | The `opentripmap` container is an nginx proxy to the commercial API and needs an API key |
| Overpass integration (restaurants) | ❌ | Container runs (Monaco extract only); never called |
| Payments | ❌ | |

## AI service (Python/Flask + Ollama, :8084)

| Feature | Status | Notes |
|---------|:------:|-------|
| `/health` | ✅ | |
| `/generate-itinerary` | ✅ | Ollama JSON mode, validated into the frontend's shape, one retry; 503 if the model is down, 502 if its output is unusable |
| `/get-recommendations` | ✅ | Same approach |
| `/chat` | ✅ | Falls back to canned answers when Ollama is down, flagged with `"source": "fallback"` |
| Chat, itinerary and recommendation history saved to MongoDB | ✅ | Best effort; never fails the request |
| Recovers when Ollama starts after the service | ✅ | |
| Tests | ✅ | 26 unit tests with stubbed Ollama and Mongo (`tests/`) |
| Quality against a real model | 🟡 | Not yet run against `llama3.1:8b`; expect to tune the prompt |
| `optimize_trip` and preference analysis | 🟡 | Only reachable through the unused `ai_queue` consumer |
| OpenRouteService routing (`get-route-info`) | ❌ | Configured in compose, not called; the gateway route returns 404 |
| Streaming responses | ❌ | |
| `openai_client.py` | 🟡 | Legacy leftover; only `test_service.py` uses it |

## Map service (Go, :8085 default)

| Feature | Status | Notes |
|---------|:------:|-------|
| Map config, geocoding (Nominatim), trip map data, user overview | 🟡 | Code exists with hardcoded Paris/Tokyo/New York trips |
| Docker Compose entry | ❌ | Not in `docker-compose.yml`; its port clashes with rabbitmq-service (also 8085) |
| Gateway proxy | ❌ | |

## RabbitMQ service (Go, :8085)

| Feature | Status | Notes |
|---------|:------:|-------|
| `/health`, `/queues`, `/metrics`, purge queue | ✅ | Queue monitoring; see issue 4 |

## Infrastructure and tooling

| Feature | Status | Notes |
|---------|:------:|-------|
| Docker Compose stack | 🟡 | Core stack builds, starts and passes the gateway smoke test. `--full` is untested and ORS is misconfigured (issue 1) |
| Per-service Dockerfiles | ✅ | Multi-stage builds; Go builds use cache mounts and no `-a` (that flag caused OOM-killed builds); `.dockerignore` files keep `node_modules` out of the build context |
| `.env.example` | ✅ | `JWT_SECRET` is required; compose refuses to start without it |
| Project init script (`scripts/init.sh`) | ✅ | Generates `JWT_SECRET`, builds before starting, pulls the model while building, then verifies gateway → trip/user service → MongoDB. About 45 s on a warm build cache, 6 s when already up. Default is the lean stack; `--full` adds the unused extras |
| Health check script (`scripts/health-check.sh`) | 🟡 | Wrong OpenTripMap and ORS ports; expects a container prefix |
| Ollama model setup (`scripts/setup-ollama.sh`) | 🟡 | Hardcodes container name `solo-travellers-ollama-1`; `init.sh` covers this |
| Go tests | 🟡 | Shared auth, gateway routing and proxy only. User, trip and booking services need a MongoDB for tests (none yet) |
| CI/CD | ❌ | |
| Integration tests in the repo | ❌ | The end-to-end run was done by hand; it should become an automated test (compose or a MongoDB test container) |
| Production compose and secrets handling | ❌ | README references a missing `docker-compose.prod.yml` |
| LICENSE file | ❌ | README links to one that doesn't exist |
| Docs referenced by README (`SELF_HOSTED_APIS.md`, `BACKEND_MIGRATION.md`) | ❌ | Deleted in commit `b613b38` |

## Suggested order of work

Done:

1. ~~Fix the two compile errors and delete the duplicate `booking-service/api/controller`.~~
2. ~~Pick one message contract and one way to return results~~ (direct HTTP through the gateway).
3. ~~Make each `cmd/main.go` use its own `services` package.~~
4. ~~Issue and validate JWTs in the gateway; stop trusting `X-User-ID`.~~
5. ~~Replace the gateway mocks for trips, discovery and AI with real calls.~~
6. ~~Remove the frontend mock fallbacks; add login and register screens, an HTTP interceptor and route guards.~~ (Map component fallbacks remain.)

Next:

7. Build the missing UI: trips list/detail/edit/delete, bookings, AI chat, profile editing.
8. Fix the Docker/config drift (issue 1), add `map-service` to compose and proxy it, then decide RabbitMQ's role (issue 4). Start the full stack once and run `scripts/health-check.sh`.
9. Turn the manual end-to-end run into automated integration tests, add tests for the user, trip and booking services, and add CI.
10. Real hotel and restaurant search (OpenTripMap / Overpass) and a real route-info endpoint (OpenRouteService).
11. Session hardening (issue 2): shorter tokens with refresh, login rate limiting.
