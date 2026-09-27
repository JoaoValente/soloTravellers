#!/usr/bin/env bash
# End-to-end smoke test against a running stack, through the frontend's nginx
# (same origin as the browser). Creates two throwaway accounts.
#
# Usage: ./scripts/e2e-test.sh          (API=http://localhost:8080/api/v1 to hit the gateway directly)
set -u
API=${API:-http://localhost:4200/api/v1}
pass=0; fail=0
check() { # name expected actual
  if [[ "$3" == "$2" ]]; then pass=$((pass+1)); echo "ok   $1"; else fail=$((fail+1)); echo "FAIL $1 (expected $2, got $3)"; fi
}
req() { # method path [body] -> sets CODE, BODY
  local m=$1 p=$2 d=${3:-}
  local out
  if [[ -n "$d" ]]; then out=$(curl -s -m 30 -w '\n%{http_code}' -X "$m" "$API$p" -H "Authorization: Bearer ${TOKEN:-}" -H 'Content-Type: application/json' -d "$d")
  else out=$(curl -s -m 30 -w '\n%{http_code}' -X "$m" "$API$p" -H "Authorization: Bearer ${TOKEN:-}"); fi
  CODE=${out##*$'\n'}; BODY=${out%$'\n'*}
}
j() { python3 -c "import sys,json; d=json.load(sys.stdin); print($1)" <<<"$BODY"; }

EMAIL="e2e.$(date +%s)@example.com"
curl -s -o /dev/null -w '%{http_code}' http://localhost:4200/trips/abc | grep -q 200 && check "SPA deep link served" 200 200 || check "SPA deep link served" 200 x

req POST /users/register "{\"email\":\"$EMAIL\",\"password\":\"short\",\"first_name\":\"Ana\",\"last_name\":\"Silva\"}"
check "register rejects short password" 400 "$CODE"; echo "     msg: $(j "d['error']")"
req POST /users/register "{\"email\":\"$EMAIL\",\"password\":\"goodpass123\",\"first_name\":\"Ana\",\"last_name\":\"Silva\"}"
check "register" 201 "$CODE"
req POST /users/login "{\"email\":\"$EMAIL\",\"password\":\"goodpass123\"}"
check "login" 200 "$CODE"; TOKEN=$(j "d['token']")

req PUT /users/profile '{"bio":"Loves hiking","location":"Porto","preferences":{"travel_style":["Backpacker"],"budget_range":"$50 - $150 per day","interests":["Food"]}}'
check "update profile" 200 "$CODE"
req PUT /users/profile '{"bio":""}'
check "clear bio" "" "$(j "d['user']['bio']")"
req PUT /users/password '{"current_password":"wrong","new_password":"newpass1234"}'
check "wrong current password is 400" 400 "$CODE"
req PUT /users/password '{"current_password":"goodpass123","new_password":"newpass1234"}'
check "change password" 200 "$CODE"

ITEMS='[{"day":1,"time":"09:00","title":"Belem Tower","description":"Tip: go early","location":{"address":"Belem","city":"Lisbon"},"category":"Sightseeing","cost":10,"duration":90},{"day":2,"time":"","title":"Alfama walk","location":{"address":"Alfama","city":"Lisbon"},"category":"Culture","cost":0,"duration":0}]'
req POST /trips "{\"title\":\"Lisbon Trip\",\"destination\":\"Lisbon, Portugal\",\"start_date\":\"2026-11-10\",\"end_date\":\"2026-11-13\",\"budget\":900,\"currency\":\"EUR\",\"type\":\"ai_generated\",\"itinerary\":$ITEMS,\"metadata\":{\"themes\":[\"a\",\"b\"]}}"
check "create trip with itinerary" 201 "$CODE"; TRIP=$(j "d['trip']['id']")
check "itinerary saved" 2 "$(j "len(d['trip']['itinerary'])")"
req POST /trips '{"title":"Bad","destination":"X","start_date":"2026-11-10","end_date":"2026-11-13","itinerary":[{"day":0,"title":"x"}]}'
check "reject itinerary day 0" 400 "$CODE"
req POST "/trips/$TRIP/itinerary" '{"day":3,"title":"Sintra day trip","location":{"address":"Sintra","city":"Lisbon"},"category":"Adventure","cost":25}'
check "add untimed itinerary item" 201 "$CODE"
ITEM=$(j "d['trip']['itinerary'][0]['id']")
req DELETE "/trips/$TRIP/itinerary/$ITEM"
check "remove itinerary item" 2 "$(j "len(d['trip']['itinerary'])")"
req PUT "/trips/$TRIP" '{"description":"","budget":0}'
check "clear description and zero budget" "0.0" "$(j "float(d['trip']['budget'])")"
req PUT "/trips/$TRIP" '{"end_date":"2026-11-01"}'
check "reject end before start on update" 400 "$CODE"
req PUT "/trips/$TRIP" '{"status":"cancelled"}'
check "cancel trip" cancelled "$(j "d['trip']['status']")"
req PUT "/trips/$TRIP" '{"status":"planning"}'
check "reopen trip" planning "$(j "d['trip']['status']")"
req GET /trips/stats
check "trip stats" 200 "$CODE"

req POST /bookings/hotels "{\"trip_id\":\"$TRIP\",\"name\":\"Casa do Alfama\",\"city\":\"Lisbon\",\"check_in\":\"2026-11-10\",\"check_out\":\"2026-11-13\",\"total_price\":240,\"currency\":\"EUR\"}"
check "add hotel reservation" 201 "$CODE"; HOTEL=$(j "d['booking']['id']")
check "no confirmation number -> pending" pending "$(j "d['booking']['status']")"
req POST /bookings/restaurants "{\"trip_id\":\"$TRIP\",\"name\":\"Taberna\",\"date\":\"2026-11-11\",\"time\":\"20:00\",\"guests\":1,\"confirmation_number\":\"ABC123\"}"
check "add restaurant reservation" 201 "$CODE"
check "with confirmation number -> confirmed" confirmed "$(j "d['booking']['status']")"
req POST /bookings/hotels '{"check_in":"2026-11-10","check_out":"2026-11-13"}'
check "reservation needs a name" 400 "$CODE"; echo "     msg: $(j "d['error']")"
req POST "/bookings/$HOTEL/confirm"
check "confirm reservation" confirmed "$(j "d['booking']['status']")"
req GET "/bookings/trip/$TRIP"
check "list trip reservations" 2 "$(j "len(d['bookings'])")"
req DELETE "/bookings/$HOTEL"
check "cancel reservation" cancelled "$(j "d['booking']['status']")"

req GET "/map/geocode?q=Lisbon%2C%20Portugal"
check "geocode" 200 "$CODE"; echo "     $(j "d['results'][0]['displayName'][:60] if d['results'] else 'no results'") $(j "(round(d['results'][0]['latitude'],2), round(d['results'][0]['longitude'],2)) if d['results'] else ''")"
TOKEN= req GET "/map/geocode?q=Paris"
check "geocode requires sign-in" 401 "$CODE"

# other user cannot see the trip
EMAIL2="e2e2.$(date +%s)@example.com"
req POST /users/register "{\"email\":\"$EMAIL2\",\"password\":\"goodpass123\",\"first_name\":\"Bo\",\"last_name\":\"B\"}"
req POST /users/login "{\"email\":\"$EMAIL2\",\"password\":\"goodpass123\"}"; TOKEN2=$(j "d['token']")
TOKEN=$TOKEN2 req GET "/trips/$TRIP"; check "other user gets 403" 403 "$CODE"

TOKEN=$(TOKEN= ; req POST /users/login "{\"email\":\"$EMAIL\",\"password\":\"newpass1234\"}"; j "d['token']")
req DELETE "/trips/$TRIP"; check "delete trip" 200 "$CODE"
req GET "/trips/$TRIP"; check "deleted trip is 404" 404 "$CODE"

echo "passed $pass, failed $fail"
[[ $fail -eq 0 ]]
