# Feature Tracker

Status of every feature in the Solo Travellers platform (last updated 2026-09-27, MVP pass).
Keep this file up to date as work lands.

**Legend:** ✅ implemented and wired end to end · 🟡 partial or limited · ❌ missing

## Summary

The MVP user journey works end to end: register → sign in → dashboard → plan a trip with AI (or by hand) → save it → view, edit, add or remove itinerary items, record reservations, see it on a map → mark it completed, cancel or delete it. Discover pre-fills the planner, the AI chat is available on every signed-in page, and the profile can be edited.

**How it was verified:** a scripted end-to-end run against the real Docker stack, going through the frontend's nginx exactly as the browser does (31 checks: auth, validation messages, profile and password, trip CRUD with itinerary, status changes, ownership, reservations, live geocoding). Go and Python unit tests pass. The Angular app compiles with no errors (verified via the Docker build; `npm run build` directly on the host was unusable during this pass due to a host-machine I/O stall unrelated to the code). A live `/generate-itinerary` call against the real `llama3.2:3b` model was exercised end to end and returned a valid plan. **Not verified:** clicking through the UI in a browser.

**Fixed in this pass:** `OLLAMA_MODEL` was configured as `llama3.2:3b` but only `llama3.1:8b` had been pulled (which also doesn't fit the container's memory limit) — every AI request failed. On this hardware, Ollama does roughly 1-2 tokens/second on CPU, so a single day's itinerary can take several minutes; every AI service timeout (chat, itinerary, recommendations) was far shorter than that, so real requests always failed or silently fell back to canned answers — timeouts are now sized for real CPU generation time (see the AI service's `README.md`). Activity costs from the model were being silently zeroed when not a clean JSON number (e.g. `"€12"`); a lenient parser now extracts them. `scripts/health-check.sh` and `setup-ollama.sh` had lost their executable bit and the health check falsely reported Mongo Express as down.

## Open issues

| # | Issue | Where |
|---|-------|-------|
| 1 | **Session hardening.** Tokens last 24 hours with no refresh or revocation and are kept in `localStorage`. No rate limiting on login. (Minimum password length is now 8.) | `shared/auth`, frontend `AuthService` |
| 2 | **Internal services trust `X-User-ID`.** Their ports are bound to localhost in compose; in production do not publish them at all. | `docker-compose.yml` |
| 3 | **AI model size vs Docker memory.** `llama3.1:8b` needs ~6 GB free inside Docker; Docker Desktop's default VM (~6 GB total) can't load it, so the default is now `llama3.2:3b`. Raise Docker's memory to use the larger model (README → AI model). | `.env`, `OLLAMA_MODEL` |
| 4 | **Geocoding uses the public Nominatim server** (1 request/second, cached in the gateway and the browser). Fine for an MVP; self-host Nominatim or use a provider before real traffic. | gateway `geocode` package |
| 5 | **Deleting an account leaves its trips and reservations** in MongoDB. There is no delete-account button in the UI for that reason. | user, trip, booking services |
| 6 | **RabbitMQ is off the request path.** Only the queue monitor and the unused `ai_queue` consumer touch it. Use it for real async work (emails, notifications) or remove it. | AI service, `rabbitmq-service` |
| 7 | **No HTTPS.** Put a TLS-terminating proxy in front of the frontend (port 4200) in production. | deployment |

Resolved in the MVP pass: hardcoded AI itinerary panel, AI plans could not be saved, planner ignored date range length, manual planner title overwrote the destination, fake chat modal, mock dashboard/profile/map data, missing trip list/detail/edit/delete UI, missing reservations UI, no profile editing, Docker/config drift (ORS mount, extras pulled in by core services, `health-check.sh` ports, `setup-ollama.sh` container name, MailHog not started by `init.sh`), raw validator errors shown to users, profile fields and trip description/budget that could not be cleared, wrong-password returning 500, AI fallback answers labelled as model answers, committed Go binaries.

## Frontend (Angular 19)

| Feature | Status | Notes |
|---------|:------:|-------|
| Routing and guards | ✅ | `/`, `/login`, `/discover` public; `/dashboard`, `/trips`, `/trips/new`, `/trips/:id`, `/profile` signed-in only; page titles set |
| Login / register | ✅ | Register then sign in; readable error messages |
| JWT interceptor | ✅ | On 401 signs out and returns to `/login?returnUrl=…` |
| Dashboard | ✅ | Real stats from trips, next-trip countdown, upcoming trips, destination ideas, quick actions |
| Trips list | ✅ | Status filters, cards, map of all trips, empty state |
| Trip detail | ✅ | Edit details, mark completed / cancel / reopen, delete, itinerary by day (add/remove), reservations, budget vs planned spend, map of stops, AI recommendations and manual-planner notes |
| AI trip planner | ✅ | Real itinerary with times, costs, tips; regenerate; save → trip page; duration follows the chosen dates (max 14 days) |
| Manual trip planner | ✅ | Title, dates, budget, routes, stays, restaurants, activities; saves and opens the trip |
| AI chat | ✅ | Floating panel on every signed-in page; sends recent turns as context; says when the model is offline |
| Discover | ✅ | Filters; "Plan a trip" pre-fills the planner |
| Profile | ✅ | View and edit bio, home base, photo link, travel style, budget, interests; change password; trips and travel map |
| Maps (Leaflet + OSM) | ✅ | Real geocoded points; popups built without HTML injection |
| Photo upload | ❌ | Profile photo is a link |
| Social: meeting other travellers | ❌ | Not built; the UI no longer advertises it |
| Unit tests | 🟡 | Default spec scaffolds only |

## Gateway service (Go, :8080)

| Feature | Status | Notes |
|---------|:------:|-------|
| JWT auth, reverse proxy, CORS | ✅ | Client-supplied `X-User-ID` is never forwarded |
| Geocoding (`/map/geocode`) | ✅ | Nominatim, cached, throttled to 1 req/s, sign-in required; tests included |
| Map config (`/map/config`) | ✅ | Static tile settings |
| Rate limiting, HTTPS | ❌ | See open issues |

## User service (Go, :8081)

| Feature | Status | Notes |
|---------|:------:|-------|
| Register / login, bcrypt, JWT | ✅ | 8-character minimum; duplicate email → 409 |
| Profile get / update | ✅ | Bio, location and avatar can be cleared |
| Password change | ✅ | Wrong current password → 400 |
| Welcome email | ✅ | SMTP (Brevo, MailHog, or log only); never blocks registration |
| Email verification / password reset | ❌ | |
| Server-side stats | ❌ | The UI computes stats from trips instead |

## Trip service (Go, :8082)

| Feature | Status | Notes |
|---------|:------:|-------|
| Trip CRUD, ownership | ✅ | Create accepts a full itinerary; update validates dates; statuses planning / confirmed / completed / cancelled |
| Itinerary items | ✅ | Add (time optional) / remove |
| Search, stats | ✅ | |
| Destination discovery | ✅ | Seeded with 12 destinations and 12 places |
| Sharing trips with other travellers | ❌ | |

## Booking service (Go, :8083)

| Feature | Status | Notes |
|---------|:------:|-------|
| Reservations (hotel, restaurant) | ✅ | Records bookings the traveller made elsewhere: name, address, dates, guests, cost, confirmation number; pending → confirmed → cancelled |
| Hotel / restaurant search | 🟡 | Endpoints return sample data and are not used by the UI |
| Booking through a provider, payments | ❌ | |

## AI service (Python/Flask + Ollama, :8084)

| Feature | Status | Notes |
|---------|:------:|-------|
| `/generate-itinerary`, `/get-recommendations`, `/chat` | ✅ | JSON-mode prompts, validated output, one retry; 503 when the model can't run, 502 when its output is unusable |
| Honest fallbacks | ✅ | Canned chat answers are flagged `"source": "fallback"` |
| Configurable model | ✅ | `OLLAMA_MODEL`, default `llama3.2:3b` |
| Concurrency | ✅ | gunicorn threaded workers so chat isn't stuck behind a long itinerary |
| Tests | ✅ | 27 unit tests with stubbed Ollama and Mongo |
| Streaming responses | ❌ | |
| OpenRouteService routing | ❌ | |

## Map service and RabbitMQ service

| Feature | Status | Notes |
|---------|:------:|-------|
| `map-service` | ❌ | Superseded by the gateway's geocoding; not in compose. Candidate for deletion. |
| `rabbitmq-service` | ✅ | Queue monitoring only (open issue 6) |

## Infrastructure and tooling

| Feature | Status | Notes |
|---------|:------:|-------|
| Docker Compose | ✅ | `docker compose up -d` starts only the core stack; heavy extras are behind `--profile extras` |
| `scripts/init.sh` | ✅ | Creates `.env`, builds, starts, pulls `OLLAMA_MODEL`, verifies |
| `scripts/health-check.sh` | ✅ | Correct ports; extras reported as optional |
| `scripts/setup-ollama.sh` | ✅ | Uses `docker compose exec`; pulls `OLLAMA_MODEL` by default |
| Same-origin production frontend | ✅ | nginx proxies `/api/` to the gateway with a 10-minute read timeout |
| Go tests | 🟡 | Shared auth, validation, gateway routing, proxy and geocoding. User, trip and booking services need MongoDB-backed tests |
| End-to-end test | ✅ | `scripts/e2e-test.sh` (31 checks) against a running stack |
| CI | ❌ | Run the Go, Python and end-to-end tests on every push |
| Production secrets handling, HTTPS | ❌ | |
| LICENSE | ❌ | No license chosen |

## Suggested next steps

1. Click through the whole journey in a browser and fix anything visual.
2. Run `scripts/e2e-test.sh`, the Go tests and the Python tests in CI.
3. Session hardening (open issue 1) and HTTPS before exposing it publicly.
4. Real hotel and restaurant search (OpenTripMap / Overpass) feeding the reservations UI.
5. Social features: share a trip, find travellers going to the same place.
