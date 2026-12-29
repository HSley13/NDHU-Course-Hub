# NDHU Student Hub 東華學生中心

A bilingual (English / 中文) campus community platform for National Dong Hwa University students. Browse department curricula, track academic progress, review courses, and connect with classmates through a community board — all in one place.

> **Database Systems Term Project — Fall 2026**
> Student: Sley HORTÈS (洪士奕) · 411221407
> Department of Computer Science and Information Engineering

---

## Table of Contents

1. [Features](#features)
2. [Architecture](#architecture)
3. [Tech Stack](#tech-stack)
4. [Database Design](#database-design)
5. [API Reference](#api-reference)
6. [Project Structure](#project-structure)
7. [Getting Started](#getting-started)
8. [Docker Deployment](#docker-deployment)
9. [Raspberry Pi Hosting](#raspberry-pi-hosting)
10. [Testing](#testing)
11. [Submission Checklist](#submission-checklist)

---

## Features

### 🎓 Course Browser
- Pre-loaded curricula for **3 departments** (CSIE, Finance, Business Management), **13 programs**, **207 courses** (incl. the 114+ CSIE IT & Intelligent Systems track)
- Filter by department, program, year, semester, required vs elective
- Bilingual course names (English + 中文)
- Credits and scheduling info at a glance

### 📊 Academic Progress Tracker
- Your department's **core (required) programs** are followed automatically on sign-up; the **elective track can be
  chosen later** (most students pick it in year 3)
- **One track per department, from your cohort's curriculum**: CSIE students who entered up to 113 choose
  Multimedia & Intelligent Computing *or* Network & System; from 114 the track is IT & Intelligent Systems.
  Enforced by a database trigger (`check_track_enrollment`); other departments' programs (minors) are separate
- Mark courses as **completed**, **in progress**, or **planned**
- See total credits earned, credits remaining, and **progress percentage** per program
- Covers department-specific, general, and elective tracks
- One enrollment per program per user; one completion record per course per user
- The same course listed in two programs (e.g. BM "Statistics II") counts for both once completed
- **Prerequisites & planner**: each course page shows its full prerequisite chain; the progress page answers
  "what can I take next?" and warns about planned courses whose prerequisites aren't done.
  Prerequisites are curated from the course sequence (`data/prerequisites.sql`), not an official NDHU list
- **Graduation audit**: per program — credits still needed, required courses still missing, courses in progress —
  plus courses shared between your programs (counted once in your total)

### 💬 Community Board
- **6 built-in categories** (Campus Life, Hualien Tips, Q&A, Confessions, Academics, Housing) plus **student-created
  categories** (names unique ignoring case, 3 per student per day); moderators can delete one, moving its posts
- Per-post and per-comment **anonymity toggle** — choose visibility each time you post
- **Markdown** in posts and comments (GFM tables, task lists, code) with a Write / Preview editor — raw HTML is never rendered
- Threaded replies (self-referencing comment → parent_comment)
- **Likes** (♥) on posts and comments, Instagram-style; “Top” sorts by likes
- **Photos and videos** on posts (up to 10) and comments (up to 4): JPEG/PNG/GIF/WebP ≤ 10 MB, MP4/WebM ≤ 50 MB.
  The type is checked from the file's content; files are stored on the server's disk behind a small storage interface
  (ready to swap for S3), and media of deleted posts stop being served
- **Reposts** (🔁) with an optional comment; the original is embedded, reposts never chain, and you can undo one
- **Hashtags**: `#tags` in posts (any script, e.g. `#期中考`) become links; filter the board by tag and see the week's trending tags
- Report system (spam, harassment, misinformation, etc.) with a **moderation queue**: moderators see reported
  content grouped by target (report count, reasons, notes, real author even when anonymous) and remove or dismiss it
- Soft deletes — posts and comments are marked `is_deleted`, not removed
- **Save posts** (☆) and **follow courses**; the Saved page shows your saved posts and a feed of new posts and reviews on followed courses
- **Search** ranked by relevance: English stemming ("studying" finds "study"), Chinese substrings
  (`期中考`), and typo tolerance ("algoritm" finds Algorithm Design and Analysis), with matches highlighted

### ⭐ Course Reviews
- Structured ratings: overall (1-5), difficulty (1-5), workload (1-5)
- One review per course per user
- Bilingual review text
- Browse reviews when looking at any course

### 🌐 Bilingual Interface
- Full EN/ZH toggle — interface, course names, category names, everything
- Language preference stored per user
- **Dark mode**: System / Light / Dark toggle, remembered per browser, applied before first paint (no flash)
- All seed data bilingual from day one

### 🔒 Security
- **Student-only registration** — the email must be a student ID address (`411321001@gms.ndhu.edu.tw`: degree digit 4/6/8, 民國 entry year, department code, class, serial). Staff addresses are rejected; department, degree, and entry year come from the ID
- Passwords stored as bcrypt hashes, never plaintext
- JWT-based authentication with HTTP-only cookies
- Input validation and SQL injection prevention via parameterized queries
- Rate limiting on auth endpoints (per client IP)
- CORS configured for frontend origin only (`FRONTEND_URL`)
- Anonymous posts, comments and reviews return `"author": null` — the author's `user_id` is never serialized

---

## Architecture

```
┌───────────────┐         ┌──────────────────┐         ┌──────────────┐
│               │  HTTP    │                  │  SQL     │              │
│   Frontend    │◄────────►│   Go Backend     │◄────────►│  PostgreSQL  │
│  (React SPA)  │  JSON    │   (REST API)     │  pgx     │   Database   │
│               │         │                  │         │              │
└───────────────┘         └──────────────────┘         └──────────────┘
     :5173                      :8080                      :5432

All three run inside Docker containers, orchestrated by docker-compose.
The professor can `docker compose up` and have the full system running.
```

### Request Flow

1. User opens browser → frontend at `http://localhost:5173`
2. Frontend sends REST requests to backend at `http://localhost:8080/api/v1/...`
3. Backend validates JWT, processes request, queries PostgreSQL via connection pool
4. Response returns as JSON; frontend renders in selected language (EN/ZH)

---

## Tech Stack

| Layer      | Technology                | Why                                                    |
|------------|---------------------------|--------------------------------------------------------|
| Backend    | **Go 1.22+**              | Fast, single binary, strong stdlib for HTTP servers     |
| Router     | **chi** (go-chi/chi)      | Lightweight, idiomatic Go router with middleware        |
| Database   | **PostgreSQL 16**         | ENUMs, CHECK constraints, partial indexes, mature FOSS  |
| DB Driver  | **pgx** (jackc/pgx)       | Native Go PostgreSQL driver, connection pooling         |
| Schema     | **Plain SQL** (initdb)    | `docs/schema.sql` + `data/seed.sql` loaded on first start |
| Auth       | **bcrypt** + **JWT**      | Industry standard password hashing + stateless tokens   |
| Frontend   | **React 18** + **Vite**   | Fast dev server, component-based UI, huge ecosystem     |
| i18n       | **react-i18next**         | Mature React internationalization library               |
| Styling    | **Tailwind CSS v4**       | Utility-first, CSS-first config via `@tailwindcss/vite`  |
| Container  | **Docker + Compose**      | One command to spin up the entire stack                  |
| Testing    | **go test** + **embedded-postgres**, **Vitest** | Real-PostgreSQL API tests without Docker |

---

## Database Design

Full documentation lives in the `docs/` folder:

- **[`docs/er_design.md`](docs/er_design.md)** — 15 entities, all attributes, relationships, cardinalities, and business rules
- **[`docs/schema.sql`](docs/schema.sql)** — Complete PostgreSQL DDL with constraints, indexes, and seed data
- **[`docs/normalization_analysis.md`](docs/normalization_analysis.md)** — BCNF verification for all 15 tables
- **[`data/ndhu_curricula.json`](data/ndhu_curricula.json)** — Curriculum data for 3 departments, 12 programs, 152 courses
- **[`data/seed.sql`](data/seed.sql)** — SQL seed script for departments, programs, courses, and categories
- **[`data/prerequisites.sql`](data/prerequisites.sql)** — 16 curated prerequisite pairs (not official)

### Entity Summary

| Entity            | Purpose                                      |
|-------------------|----------------------------------------------|
| User              | Student accounts with NDHU email validation   |
| Department        | CSIE, FIN, BM — with bilingual names          |
| Program           | Tracks within departments (required/elective) |
| Course            | Individual courses with credits and scheduling|
| UserEnrollment    | Student ↔ Program registration                |
| CoursePrerequisite| Course → Course requirement (acyclic)         |
| Bookmark          | Student ↔ saved Post                          |
| CourseFollow      | Student ↔ followed Course (feed)              |
| CourseCompletion   | Student ↔ Course progress tracking            |
| Category          | Community board categories (6 bilingual)      |
| Post              | Community posts with anonymity toggle         |
| Comment           | Threaded replies with anonymity toggle        |
| CourseReview      | Structured course ratings and reviews         |
| ContentLike       | Polymorphic likes on posts+comments           |
| Report            | Reports on posts, comments, and reviews; records which moderator closed them |

### Key Design Decisions

- **Polymorphic targeting**: ContentLike and Report tables use `target_type` ENUM + `target_id` to work with both posts and comments
- **Self-referencing FK**: `Comment.parent_comment_id → Comment.comment_id` for threaded replies
- **Soft deletes**: `is_deleted` boolean on Post and Comment (preserves thread structure)
- **Progress computed at query time**: No stored percentage — avoids update anomalies when courses are added/removed
- **Partial indexes**: PostgreSQL `WHERE` clauses on indexes to skip deleted/inactive rows
- **Recursive queries**: `WITH RECURSIVE` walks the prerequisite graph; a trigger uses the same technique to reject cycles
- **Views**: `course_equivalence` derives same-course pairs instead of storing them
- **Search indexes**: a weighted full-text *expression* index (no stored tsvector, so `post` stays in 3NF) plus `pg_trgm` trigram indexes; a test checks via `EXPLAIN` that the planner uses them at 20k rows
- **Moderation**: the queue aggregates pending reports per target with `GROUP BY` + `array_agg(DISTINCT …)`; a decision closes all of them and hides the content in one transaction, and a `CHECK` keeps `status` and `resolved_at` consistent. The moderator flag is re-read from the database on every request, so revoking it is immediate
- **Set operations & HAVING**: the audit computes missing courses as `required EXCEPT done` and shared courses with `GROUP BY … HAVING COUNT(DISTINCT program_id) > 1`

---

## API Reference

Base URL: `http://localhost:8080/api/v1`

### Authentication

| Method | Endpoint           | Description              | Auth |
|--------|--------------------|--------------------------|------|
| POST   | `/auth/register`   | Create account           | No   |
| POST   | `/auth/login`      | Login, receive JWT       | No   |
| POST   | `/auth/logout`     | Clear JWT cookie         | Yes  |
| GET    | `/auth/me`         | Get current user profile | Yes  |

### Users

| Method | Endpoint                | Description                  | Auth |
|--------|-------------------------|------------------------------|------|
| PUT    | `/users/me`             | Update profile               | Yes  |
| PUT    | `/users/me/language`    | Switch language preference    | Yes  |
| DELETE | `/users/me`             | Deactivate account           | Yes  |

### Departments & Programs

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| GET    | `/departments`                     | List all departments           | No   |
| GET    | `/departments/:id`                 | Get department details         | No   |
| GET    | `/departments/:id/programs`        | List programs in a department  | No   |
| GET    | `/programs/:id`                    | Get program with its courses   | No   |
| GET    | `/programs/:id/courses`            | List courses in a program      | No   |

### Courses

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| GET    | `/courses`                         | List/search courses            | No   |
| GET    | `/courses/:code`                   | Course details + review averages | No |

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| GET    | `/courses/:code/prerequisites`     | Prerequisite chain (recursive) + courses it unlocks | No |
| GET    | `/planner`                         | Courses I can take next + prerequisite warnings | Yes |
| GET    | `/audit`                           | Graduation audit across my programs | Yes |

`GET /courses` filters: `department_id`, `program_id`, `year`, `semester`,
`required=true|false`, and `q` (matches code or either name as a substring, or
the English name fuzzily).

`GET /posts?q=` matches full-text (English stemming), substrings (needed for
Chinese), or fuzzy (trigram) matches; with `q`, `sort` defaults to `relevance`
(`new` and `top` still work). Fuzzy matching needs a trigram word similarity of
0.6, so a dropped letter in a very short word may not match.

### Academic Progress (Enrollment & Completion)

| Method | Endpoint                           | Description                        | Auth |
|--------|------------------------------------|------------------------------------|------|
| GET    | `/enrollments`                     | List my enrollments (with progress) | Yes  |
| POST   | `/enrollments`                     | Enroll in a program (409 if it breaks the one-track / cohort rule) | Yes  |
| POST   | `/enrollments/core`                | Follow all required programs of my department | Yes  |
| DELETE | `/enrollments/:id`                 | Drop a program enrollment          | Yes  |
| GET    | `/enrollments/:id/progress`        | Get progress for one enrollment    | Yes  |
| GET    | `/completions`                     | List my course completions         | Yes  |
| POST   | `/completions`                     | Mark a course completed/in-progress/planned | Yes |
| PUT    | `/completions/:id`                 | Update completion status or grade  | Yes  |
| DELETE | `/completions/:id`                 | Remove completion record           | Yes  |

### Community Board

| Method | Endpoint                           | Description                    | Auth    |
|--------|------------------------------------|--------------------------------|---------|
| GET    | `/categories`                      | List board categories          | No      |
| POST   | `/categories`                      | Create a category (`name_en` and/or `name_zh`, `description`) | Yes |
| GET    | `/posts`                           | List posts (filter, search, sort, page) | No |
| GET    | `/posts?tag=期中考`                 | Posts with a hashtag (case-insensitive, `#` optional) | No |
| POST   | `/posts/:id/repost`                | Repost (`body` comment, `category_id` optional); one live repost per student | Yes |
| DELETE | `/posts/:id/repost`                | Undo my repost of this post    | Yes  |
| GET    | `/hashtags/trending?limit=10`      | Most-used tags on live posts in the last 7 days | No |
| GET    | `/posts/:id`                       | Get post with comments         | No      |
| POST   | `/posts`                           | Create a post                  | Yes     |
| PUT    | `/posts/:id`                       | Edit own post                  | Yes     |
| DELETE | `/posts/:id`                       | Soft-delete own post           | Yes     |

### Comments

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| POST   | `/posts/:id/comments`              | Add comment to post            | Yes  |
| PUT    | `/comments/:id`                    | Edit own comment               | Yes  |
| DELETE | `/comments/:id`                    | Soft-delete own comment        | Yes  |

### Course Reviews

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| GET    | `/courses/:code/reviews`           | List reviews for a course      | No   |
| POST   | `/courses/:code/reviews`           | Write a review                 | Yes  |
| PUT    | `/reviews/:id`                     | Edit own review                | Yes  |
| DELETE | `/reviews/:id`                     | Delete own review              | Yes  |

### Photos & Videos

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| POST   | `/uploads`                         | Upload one file (multipart field `file`) → `{media_id, url, kind}` | Yes |
| DELETE | `/uploads/:id`                     | Remove one of my uploads that isn't posted yet | Yes |
| GET    | `/media/:key`                      | The file (supports `Range`, so videos can seek) | No* |

Publish with `media_ids` on `POST /posts` (≤ 10) or `POST /posts/:id/comments` (≤ 4); with media,
the text is optional. Posts and comments carry a `media` array. *Unposted uploads are visible only
to their uploader, and media of deleted posts or comments are not served. A student can have at most
20 unposted uploads.

### Likes

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| PUT    | `/likes/:type/:id`                 | Like a post or comment (`type` = `post` \| `comment`) | Yes |
| DELETE | `/likes/:type/:id`                 | Unlike                         | Yes  |

Both return `{liked, like_count}`. Liking is idempotent: **201** the first time, **200** after that.
Posts and comments carry `like_count` and `liked` (for the current viewer).

### Saved Posts & Followed Courses

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| GET    | `/bookmarks`                       | My saved posts (newest first)  | Yes  |
| PUT    | `/bookmarks/:postId`               | Save a post (idempotent)       | Yes  |
| DELETE | `/bookmarks/:postId`               | Un-save a post                 | Yes  |
| GET    | `/follows`                         | Courses I follow               | Yes  |
| PUT    | `/courses/:code/follow`            | Follow a course (idempotent)   | Yes  |
| DELETE | `/courses/:code/follow`            | Unfollow a course              | Yes  |
| GET    | `/feed?limit=30`                   | New posts & reviews on followed courses | Yes |

### Reports

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| POST   | `/reports`                         | Report a post, comment, or review | Yes |
| GET    | `/reports`                         | List my own reports            | Yes  |

### Moderation (moderators only — others get 403)

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| GET    | `/moderation/reports`              | Pending reports grouped by target, most-reported first | Moderator |
| DELETE | `/categories/:id?move_to=:id`     | Delete a category, moving its posts first | Moderator |
| POST   | `/moderation/decisions`            | `{target_type, target_id, action: "remove" \| "dismiss"}` — closes every pending report on that target | Moderator |

There is no way to become a moderator from the app. Grant it in SQL:

```sql
UPDATE "user" SET is_moderator = TRUE WHERE username = 'your_username';
```

---

### Response conventions

- Errors are always `{"error": "message"}` with a meaningful status
  (400 validation, 401 auth, 403 not a moderator, 404 missing/not yours, 409 duplicate).
- Lists return `[]`, never `null`. `GET /posts` returns
  `{"posts": [...], "page", "limit", "has_more"}`; `GET /courses/:code/reviews`
  returns `{"summary": {review_count, avg_rating, ...}, "reviews": [...]}`.
- Progress is measured against the program's `required_credits`; programs with
  no fixed requirement (seeded as 0) use the sum of their course credits.

---

## Project Structure

```
ndhu-course-system/
├── README.md                     ← You are here
├── backend/
│   ├── cmd/
│   │   └── server/
│   │       └── main.go           ← Entry point
│   ├── internal/
│   │   ├── config/               ← Environment config loader
│   │   ├── database/             ← PostgreSQL connection + pool
│   │   ├── handler/              ← HTTP handlers (one per domain)
│   │   ├── middleware/           ← Auth JWT, CORS, rate limit, logging
│   │   ├── model/                ← Go structs matching DB tables
│   │   └── router/               ← chi route registration + API integration tests
│   ├── go.mod
│   ├── go.sum
│   └── Makefile
├── frontend/
│   ├── public/
│   ├── src/
│   │   ├── components/           ← Reusable UI components
│   │   ├── pages/                ← Page-level components
│   │   ├── styles/               ← Tailwind theme + shared classes
│   │   ├── utils/                ← API client, auth context, data hook
│   │   ├── i18n/                 ← EN + ZH translation files
│   │   └── test/                 ← Vitest unit tests
│   ├── package.json
│   └── vite.config.js
├── data/
│   ├── ndhu_curricula.json       ← Raw curriculum data (152 courses)
│   ├── seed.sql                  ← SQL seed for departments, programs, courses
│   └── prerequisites.sql         ← Curated prerequisite pairs
├── docs/
│   ├── er_design.md              ← ER diagram documentation
│   ├── schema.sql                ← Full PostgreSQL DDL
│   └── normalization_analysis.md ← BCNF verification
├── docker/
│   ├── Dockerfile.backend
│   ├── Dockerfile.frontend
│   └── nginx.conf                ← Frontend reverse proxy config
├── docker-compose.yml
└── scripts/
    ├── seed.sh                   ← Load schema + seed data (manual setup)
    └── backup.sh                 ← Database backup utility
```

---

## Getting Started

### Prerequisites

- **Go 1.22+** — [go.dev/dl](https://go.dev/dl/)
- **Node.js 22.12+** — [nodejs.org](https://nodejs.org/)
- **PostgreSQL 16** — or just use Docker (recommended)
- **Docker + Docker Compose** — [docs.docker.com](https://docs.docker.com/get-docker/)

### Quick Start (Docker — Recommended)

The professor (or anyone) can get the whole system running in one command:

```bash
# Clone the project
git clone <repo-url>
cd ndhu-course-system

# Start everything — database, backend, frontend
docker compose up --build

# That's it! Open http://localhost:5173 in your browser.
```

On macOS without Docker Desktop, the CLI plus [Colima](https://github.com/abiosoft/colima) works:

```bash
brew install docker docker-compose docker-buildx colima
colima start --cpu 4 --memory 6 --disk 20 --vm-type vz
# Compose and Buildx are plugins; point Docker at them once:
#   ~/.docker/config.json → "cliPluginsExtraDirs": ["/opt/homebrew/lib/docker/cli-plugins"]
```

This will:
1. Spin up PostgreSQL 16 with the schema and seed data auto-loaded
2. Build and start the Go backend on port 8080
3. Build and serve the React frontend on port 5173

### Manual Setup (Development)

```bash
# 1–2. Create the database and load schema + seed data
scripts/seed.sh          # uses DB_HOST/DB_PORT/DB_USER/DB_PASSWORD/DB_NAME

# 3. Start the Go backend
cd backend
cp .env.example .env     # Edit with your DB credentials
go mod download
make run                 # or: go run ./cmd/server
# Backend now running on http://localhost:8080

# 4. Start the React frontend
cd ../frontend
npm install
npm run dev
# Frontend now running on http://localhost:5173 — it proxies /api to :8080,
# so the auth cookie works exactly as it does behind nginx
```

### Environment Variables

For manual setup, create `backend/.env` (`cp backend/.env.example backend/.env`).
For Docker, put overrides in a root `.env` (see [`.env.example`](.env.example)).
With `ENV=production` the backend refuses to start on the default `JWT_SECRET`.

```env
# Server
PORT=8080
ENV=development

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=ndhu_student_hub
DB_SSLMODE=disable

# Auth
JWT_SECRET=change-this-to-a-random-string-in-production
JWT_EXPIRY=24h

# CORS
FRONTEND_URL=http://localhost:5173

# Uploaded photos and videos
UPLOAD_DIR=uploads
```

---

## Docker Deployment

See [`docker-compose.yml`](docker-compose.yml). Three services:

| Service    | Image / build                         | Port (host)     |
|------------|---------------------------------------|-----------------|
| `db`       | `postgres:16` (Debian)                | not published   |
| `backend`  | `docker/Dockerfile.backend` (Go 1.22) | `8080`          |
| `frontend` | `docker/Dockerfile.frontend` (Node 24 build → nginx) | `5173` |

nginx serves the SPA and proxies `/api/` to the backend, so the browser only
ever talks to one origin.

### Key Docker Details

- **Database auto-seeds**: PostgreSQL's `docker-entrypoint-initdb.d/` runs `.sql` files alphabetically on first start. Schema goes first (`01-`), seed data second (`02-`).
- **Health checks**: the backend waits for PostgreSQL, and nginx waits for a healthy backend (`/health`).
- **Reseeding**: init scripts only run on an empty volume — `docker compose down -v` to start fresh.
- **Persistent volumes**: `pgdata` keeps the database and `uploads` keeps photos/videos across container restarts.
- **Upload size**: nginx accepts request bodies up to 55 MB; the backend enforces 10 MB per image and 50 MB per video.
- **Single command**: `docker compose up --build` → full running system.

---

## Raspberry Pi Hosting

For hosting on a Raspberry Pi (ARM64), the same Docker Compose file works with multi-arch images:

```bash
# On Raspberry Pi (Debian/Ubuntu)
# 1. Install Docker
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER

# 2. Clone and start
git clone <repo-url>
cd ndhu-course-system
docker compose up -d --build

# 3. Access from other devices on the same network
# Find your Pi's IP: hostname -I
# Open http://<pi-ip>:5173 on any browser
```

### Production Tips for Pi

- Use `restart: unless-stopped` (already configured) so containers survive reboots
- `cp .env.example .env` and set `ENV=production`, a random `JWT_SECRET`
  (`openssl rand -hex 32`), a `DB_PASSWORD`, and `FRONTEND_URL=http://<pi-ip>:5173`
  (set `DB_PASSWORD` before the first start — Postgres only reads it when the volume is created)
- PostgreSQL on Pi: consider reducing `shared_buffers` to `64MB` for 2GB Pi models
- Use `docker compose logs -f` to monitor

---

## Testing

### Backend

```bash
cd backend
make test         # go test ./... — unit tests + end-to-end API tests
make test-short   # unit tests only, no database
```

The API tests in [`backend/internal/router/api_test.go`](backend/internal/router/api_test.go)
start a throwaway **PostgreSQL 16** via
[embedded-postgres](https://github.com/fergusstrange/embedded-postgres)
(binaries are downloaded once and cached — no Docker needed), load
`docs/schema.sql` + `data/seed.sql`, and drive the real router over HTTP with a
cookie jar. Set `TEST_DATABASE_URL` to use an existing empty database instead.
They cover every item in the checklist below.

### Frontend

```bash
cd frontend
npm test          # Vitest: comment tree, localization, API client
```

### Test Cases Checklist

**Authentication:**
- [x] Register with valid NDHU email → success
- [x] Register with non-NDHU email → 400 error
- [x] Register duplicate email → 409 conflict
- [x] Login with correct credentials → JWT returned
- [x] Login with wrong password → 401 error
- [x] Access protected route without JWT → 401 error

**Course Browser:**
- [x] List all departments → 3 departments returned
- [x] List programs for CSIE → 6 programs (3 required, 3 tracks across cohorts)
- [x] List courses for CSIE_FUND → 9 courses with bilingual names
- [x] Get course details → includes credits, year, semester

**Academic Progress:**
- [x] Enroll in a program → enrollment created
- [x] Second track in the same department → 409; track not offered to your entry year → 409
- [x] Follow core programs only (no track) → 3 CSIE required programs, repeatable
- [x] Duplicate enrollment in same program → 409 conflict
- [x] Mark courses as completed → completion records created
- [x] Get progress → correct credit count and percentage
- [x] Remove completion → progress recalculated

**Community Board:**
- [x] Create post with anonymity ON → author hidden in response
- [x] Create post with anonymity OFF → author shown
- [x] Add threaded reply → parent_comment_id set correctly
- [x] Like a post → like count incremented; liking again is a no-op
- [x] Unlike → count decremented; unliking again → 404
- [x] Top sort orders by likes
- [x] Soft-delete post → `is_deleted = true`, not removed from DB

**Course Reviews:**
- [x] Write a review → ratings stored (1-5 each)
- [x] Write second review for same course → 409 conflict
- [x] List reviews → average ratings computed

**Moderation:**
- [x] Students get 403 on the queue; revoking the flag takes effect without logging out
- [x] Three reports on one post → one queue item with `report_count = 3`, distinct reasons, the real author
- [x] Remove → post hidden, all its reports `resolved` with `resolved_by`; deciding again → 404
- [x] Dismiss → content stays, reports `dismissed`
- [x] `status = 'resolved'` without `resolved_at` → rejected by the CHECK

**Bilingual:**
- [x] All catalog and category responses carry both `name_en` and `name_zh`; the UI picks one
- [x] Set language preference to ZH / reject unsupported languages
- [x] Course search matches Chinese names (`?q=資料結構`)

---

## Submission Checklist

Per the [Term Project Guide](docs/15TermProjectGuide.pdf):

- [x] **Source code**: Backend (Go) + Frontend (React) in this repo
- [x] **Data files**: `data/ndhu_curricula.json`, `data/seed.sql`
- [x] **Resources**: `docs/schema.sql` (DDL), Docker configs
- [x] **Test cases**: `backend/internal/router/api_test.go`, `frontend/src/test/`
- [x] **README**: This file — setup, architecture, API docs
- [ ] **Final Report (PDF)**: draft in [`docs/report/`](docs/report/) (LaTeX); build with `docs/report/build.sh` → `docs/report/report.pdf`
- [ ] **Demo Video (≤ 10 min)**: timed script in [`docs/DEMO_SCRIPT.md`](docs/DEMO_SCRIPT.md); demo data via `scripts/demo_data.sh`
- [x] **Docker one-command setup**: `docker compose up --build` (verified on Apple Silicon with Colima: all three containers healthy, data and uploads persist across restarts)

---

## Development Timeline

| Phase                     | Tasks                                             | Status     |
|---------------------------|---------------------------------------------------|------------|
| 1. Design                 | ER diagram, schema, normalization, API design      | ✅ Done    |
| 2. Data Collection        | NDHU curricula for 3 departments (152 courses)     | ✅ Done    |
| 3. Backend Implementation | Go API, authentication, all CRUD endpoints         | ✅ Done    |
| 4. Frontend Implementation| React SPA, i18n, all pages                         | ✅ Done    |
| 5. Docker & Deployment    | Compose file, Dockerfiles, Pi setup                | 🟡 Configured, not yet run on Docker/Pi |
| 6. Testing                | API tests, edge cases, bilingual verification      | ✅ Done    |
| 7. Report & Demo          | PDF report, ≤10 min demo video                     | 🔲 Pending |

---

## License

Academic project — National Dong Hwa University, Fall 2026.
