#!/usr/bin/env bash
# Loads demo accounts and a few posts through the real API, for recording
# the demo video. Run it against a freshly seeded database with the backend
# running:
#
#   scripts/demo_data.sh                       # API at http://localhost:8080
#   API=http://localhost:8081/api/v1 scripts/demo_data.sh
#   docker compose --profile demo run --rm demo-data   # from Docker, any OS
#
# Accounts (password for all: demo-password):
#   411321001@gms.ndhu.edu.tw  alice  — CSIE, entered 113 (3rd year)
#   411521001@gms.ndhu.edu.tw  ben    — CSIE, entered 115 (freshman)
#   611321001@gms.ndhu.edu.tw  mod    — CSIE master's student, made moderator
#
# Making "mod" a moderator needs psql; set PSQL to the command that opens
# the database (default: psql ndhu_student_hub).
set -euo pipefail

API="${API:-http://localhost:8080/api/v1}"
PSQL="${PSQL:-psql ndhu_student_hub}"
PASSWORD="demo-password"
JAR_DIR="$(mktemp -d)"
trap 'rm -rf "$JAR_DIR"' EXIT

# call USER METHOD PATH [JSON] — sends a request as USER, prints the body
call() {
  local user=$1 method=$2 path=$3 body=${4:-}
  curl -sS -f -X "$method" -b "$JAR_DIR/$user" -c "$JAR_DIR/$user" \
    -H 'Content-Type: application/json' ${body:+-d "$body"} "$API$path"
}

# field JSON NAME — extracts a top-level field (no jq dependency)
field() { python3 -c "import sys,json;print(json.load(sys.stdin)['$1'])"; }

register() {
  local user=$1 email=$2 name=$3
  call "$user" POST /auth/register \
    "{\"email\":\"$email\",\"username\":\"$user\",\"display_name\":\"$name\",\"password\":\"$PASSWORD\"}" >/dev/null
  echo "registered $user ($email)"
}

if call alice POST /auth/login "{\"email\":\"411321001@gms.ndhu.edu.tw\",\"password\":\"$PASSWORD\"}" >/dev/null 2>&1; then
  echo "demo data is already loaded — log in with any account above, password: $PASSWORD"
  exit 0
fi

register alice 411321001@gms.ndhu.edu.tw "Alice Chen"
register ben   411521001@gms.ndhu.edu.tw "Ben Lin"
register mod   611321001@gms.ndhu.edu.tw "Mod Wang"

# Alice: core programs, a track, and some finished courses
call alice POST /enrollments/core >/dev/null
call alice POST /enrollments '{"program_id":"CSIE_ELEC_MIC"}' >/dev/null
for code in CSIE_100 CSIE_101 CSIE_102 MATH_101 MATH_102; do
  call alice POST /completions "{\"course_code\":\"$code\",\"status\":\"completed\"}" >/dev/null
done
call alice POST /completions '{"course_code":"CSIE_202","status":"in_progress"}' >/dev/null
echo "alice: core programs + Multimedia track, 5 courses completed"

# Ben: a freshman, core programs only (track chosen later)
call ben POST /enrollments/core >/dev/null
call ben POST /completions '{"course_code":"CSIE_101","status":"in_progress"}' >/dev/null
echo "ben: core programs only"

# A few posts, with hashtags and Markdown
P1=$(call alice POST /posts "$(cat <<'JSON'
{"category_id":5,"course_code":"CSIE_202","title":"Data Structures midterm: what helped me",
 "body":"Three things that worked for me:\n\n1. Draw every **linked list** operation on paper\n2. Re-implement the stack and queue from scratch\n3. Past exams — the TA posts them on e-Learning\n\nGood luck everyone #期中考 #DataStructures"}
JSON
)" | field post_id)
P2=$(call ben POST /posts '{"category_id":2,"title":"Best 牛肉麵 near campus?","body":"Just moved to Shoufeng, any recommendations? #花蓮美食 #freshman"}' | field post_id)
call mod POST /posts '{"category_id":1,"title":"Welcome to NDHU Student Hub","body":"Be kind, tag your posts, and use **Report** for anything that breaks the rules. #welcome"}' >/dev/null
call ben POST "/posts/$P1/comments" '{"body":"Thanks! Did you use the textbook exercises?"}' >/dev/null
call alice POST "/posts/$P2/comments" '{"body":"Try the place across from the 7-11 on Zhixue St. #花蓮美食"}' >/dev/null
call ben PUT "/likes/post/$P1" >/dev/null
call mod PUT "/likes/post/$P1" >/dev/null
echo "posts: #$P1 (alice), #$P2 (ben), welcome post (mod)"

if $PSQL -c "UPDATE \"user\" SET is_moderator = TRUE WHERE username = 'mod'" >/dev/null 2>&1; then
  echo "mod is now a moderator"
else
  echo "could not run '$PSQL' — make mod a moderator by hand:"
  echo "  UPDATE \"user\" SET is_moderator = TRUE WHERE username = 'mod';"
fi
echo "done — log in with any account above, password: $PASSWORD"
