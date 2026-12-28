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
- Pre-loaded curricula for **3 departments** (CSIE, Finance, Business Management), **12 programs**, **147 courses**
- Filter by department, program, year, semester, required vs elective
- Bilingual course names (English + 中文)
- Credits and scheduling info at a glance

### 📊 Academic Progress Tracker
- Select your department and program upon signup
- Mark courses as **completed**, **in progress**, or **planned**
- See total credits earned, credits remaining, and **progress percentage** per program
- Covers department-specific, general, and elective tracks
- One enrollment per program per user; one completion record per course per user

### 💬 Community Board
- **8 categories**: Campus Life, Hualien Tips, Q&A, Confessions, Academics, Housing, Lost & Found, Marketplace
- Per-post and per-comment **anonymity toggle** — choose visibility each time you post
- Threaded replies (self-referencing comment → parent_comment)
- Upvote / downvote system (one vote per user per target)
- Report system for moderation (spam, harassment, misinformation, etc.)
- Soft deletes — posts and comments are marked `is_deleted`, not removed

### ⭐ Course Reviews
- Structured ratings: overall (1-5), difficulty (1-5), workload (1-5)
- One review per course per user
- Bilingual review text
- Browse reviews when looking at any course

### 🌐 Bilingual Interface
- Full EN/ZH toggle — interface, course names, category names, everything
- Language preference stored per user
- All seed data bilingual from day one

### 🔒 Security
- **Student-only registration** — email must end with `@gms.ndhu.edu.tw`
- Passwords stored as bcrypt hashes, never plaintext
- JWT-based authentication with HTTP-only cookies
- Input validation and SQL injection prevention via parameterized queries
- Rate limiting on auth endpoints
- CORS configured for frontend origin only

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
| Migrations | **golang-migrate**        | Version-controlled SQL migration files                  |
| Auth       | **bcrypt** + **JWT**      | Industry standard password hashing + stateless tokens   |
| Frontend   | **React 18** + **Vite**   | Fast dev server, component-based UI, huge ecosystem     |
| i18n       | **react-i18next**         | Mature React internationalization library               |
| Styling    | **Tailwind CSS**          | Utility-first, rapid UI development, responsive         |
| Container  | **Docker + Compose**      | One command to spin up the entire stack                  |

---

## Database Design

Full documentation lives in the `docs/` folder:

- **[`docs/er_design.md`](docs/er_design.md)** — 12 entities, all attributes, relationships, cardinalities, and business rules
- **[`docs/schema.sql`](docs/schema.sql)** — Complete PostgreSQL DDL with constraints, indexes, and seed data
- **[`docs/normalization_analysis.md`](docs/normalization_analysis.md)** — BCNF verification for all 12 tables
- **[`data/ndhu_curricula.json`](data/ndhu_curricula.json)** — Curriculum data for 3 departments, 12 programs, 147 courses
- **[`data/seed.sql`](data/seed.sql)** — SQL seed script for departments, programs, courses, and categories

### Entity Summary

| Entity            | Purpose                                      |
|-------------------|----------------------------------------------|
| User              | Student accounts with NDHU email validation   |
| Department        | CSIE, FIN, BM — with bilingual names          |
| Program           | Tracks within departments (required/elective) |
| Course            | Individual courses with credits and scheduling|
| UserEnrollment    | Student ↔ Program registration                |
| CourseCompletion   | Student ↔ Course progress tracking            |
| Category          | Community board categories (8 bilingual)      |
| Post              | Community posts with anonymity toggle         |
| Comment           | Threaded replies with anonymity toggle        |
| CourseReview      | Structured course ratings and reviews         |
| Vote              | Polymorphic upvote/downvote on posts+comments |
| Report            | Moderation reports on posts+comments          |

### Key Design Decisions

- **Polymorphic targeting**: Vote and Report tables use `target_type` ENUM + `target_id` to work with both posts and comments
- **Self-referencing FK**: `Comment.parent_comment_id → Comment.comment_id` for threaded replies
- **Soft deletes**: `is_deleted` boolean on Post and Comment (preserves thread structure)
- **Progress computed at query time**: No stored percentage — avoids update anomalies when courses are added/removed
- **Partial indexes**: PostgreSQL `WHERE` clauses on indexes to skip deleted/inactive rows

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
| GET    | `/courses/:code`                   | Get course details + reviews   | No   |

### Academic Progress (Enrollment & Completion)

| Method | Endpoint                           | Description                        | Auth |
|--------|------------------------------------|------------------------------------|------|
| GET    | `/enrollments`                     | List my program enrollments        | Yes  |
| POST   | `/enrollments`                     | Enroll in a program                | Yes  |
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
| GET    | `/posts`                           | List posts (filter by category)| No      |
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

### Votes

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| POST   | `/votes`                           | Upvote or downvote             | Yes  |
| DELETE | `/votes/:id`                       | Remove own vote                | Yes  |

### Reports

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| POST   | `/reports`                         | Report a post or comment       | Yes  |

---

## Project Structure

```
NDHU Course System/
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
│   │   ├── router/               ← chi route registration
│   │   └── service/              ← Business logic layer
│   ├── migrations/               ← SQL migration files (up/down)
│   ├── go.mod
│   ├── go.sum
│   └── Makefile
├── frontend/
│   ├── public/
│   ├── src/
│   │   ├── components/           ← Reusable UI components
│   │   ├── pages/                ← Page-level components
│   │   ├── styles/               ← Tailwind config + globals
│   │   ├── utils/                ← API client, auth helpers
│   │   └── i18n/                 ← EN + ZH translation files
│   ├── package.json
│   └── vite.config.js
├── data/
│   ├── ndhu_curricula.json       ← Raw curriculum data (147 courses)
│   └── seed.sql                  ← SQL seed for departments, programs, courses
├── docs/
│   ├── er_design.md              ← ER diagram documentation
│   ├── schema.sql                ← Full PostgreSQL DDL
│   └── normalization_analysis.md ← BCNF verification
├── docker/
│   ├── Dockerfile.backend
│   ├── Dockerfile.frontend
│   └── nginx.conf                ← Frontend reverse proxy config
├── docker-compose.yml
├── scripts/
│   ├── seed.sh                   ← Load schema + seed data
│   └── backup.sh                 ← Database backup utility
└── test/
    ├── api/                      ← API integration tests
    └── testdata/                 ← Test fixtures
```

---

## Getting Started

### Prerequisites

- **Go 1.22+** — [go.dev/dl](https://go.dev/dl/)
- **Node.js 20+** — [nodejs.org](https://nodejs.org/)
- **PostgreSQL 16** — or just use Docker (recommended)
- **Docker + Docker Compose** — [docs.docker.com](https://docs.docker.com/get-docker/)

### Quick Start (Docker — Recommended)

The professor (or anyone) can get the whole system running in one command:

```bash
# Clone the project
git clone <repo-url>
cd "NDHU Course System"

# Start everything — database, backend, frontend
docker compose up --build

# That's it! Open http://localhost:5173 in your browser.
```

This will:
1. Spin up PostgreSQL 16 with the schema and seed data auto-loaded
2. Build and start the Go backend on port 8080
3. Build and serve the React frontend on port 5173

### Manual Setup (Development)

```bash
# 1. Start PostgreSQL (if not using Docker)
createdb ndhu_student_hub

# 2. Load schema and seed data
psql -d ndhu_student_hub -f docs/schema.sql
psql -d ndhu_student_hub -f data/seed.sql

# 3. Start the Go backend
cd backend
cp .env.example .env     # Edit with your DB credentials
go mod download
go run cmd/server/main.go
# Backend now running on http://localhost:8080

# 4. Start the React frontend
cd ../frontend
npm install
npm run dev
# Frontend now running on http://localhost:5173
```

### Environment Variables

Create `backend/.env`:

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
```

---

## Docker Deployment

### docker-compose.yml

```yaml
version: "3.9"

services:
  db:
    image: postgres:16-alpine
    container_name: ndhu-db
    restart: unless-stopped
    environment:
      POSTGRES_DB: ndhu_student_hub
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    ports:
      - "5432:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data
      - ./docs/schema.sql:/docker-entrypoint-initdb.d/01-schema.sql
      - ./data/seed.sql:/docker-entrypoint-initdb.d/02-seed.sql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 5s
      timeout: 5s
      retries: 5

  backend:
    build:
      context: ./backend
      dockerfile: ../docker/Dockerfile.backend
    container_name: ndhu-backend
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      PORT: "8080"
      ENV: production
      DB_HOST: db
      DB_PORT: "5432"
      DB_USER: postgres
      DB_PASSWORD: postgres
      DB_NAME: ndhu_student_hub
      DB_SSLMODE: disable
      JWT_SECRET: change-me-in-production
      JWT_EXPIRY: 24h
      FRONTEND_URL: http://localhost:5173
    depends_on:
      db:
        condition: service_healthy

  frontend:
    build:
      context: ./frontend
      dockerfile: ../docker/Dockerfile.frontend
    container_name: ndhu-frontend
    restart: unless-stopped
    ports:
      - "5173:80"
    depends_on:
      - backend

volumes:
  pgdata:
```

### Key Docker Details

- **Database auto-seeds**: PostgreSQL's `docker-entrypoint-initdb.d/` runs `.sql` files alphabetically on first start. Schema goes first (`01-`), seed data second (`02-`).
- **Health check**: Backend waits for PostgreSQL to be ready before starting.
- **Persistent volume**: `pgdata` keeps database across container restarts.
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
cd "NDHU Course System"
docker compose up -d --build

# 3. Access from other devices on the same network
# Find your Pi's IP: hostname -I
# Open http://<pi-ip>:5173 on any browser
```

### Production Tips for Pi

- Use `restart: unless-stopped` (already configured) so containers survive reboots
- Set proper `JWT_SECRET` in an `.env` file, not inline
- PostgreSQL on Pi: consider reducing `shared_buffers` to `64MB` for 2GB Pi models
- Use `docker compose logs -f` to monitor

---

## Testing

### Backend Tests

```bash
cd backend
go test ./... -v
```

### API Integration Tests

```bash
# With the system running:
cd test/api
# Run test scripts against localhost:8080
```

### Test Cases Checklist

**Authentication:**
- [ ] Register with valid NDHU email → success
- [ ] Register with non-NDHU email → 400 error
- [ ] Register duplicate email → 409 conflict
- [ ] Login with correct credentials → JWT returned
- [ ] Login with wrong password → 401 error
- [ ] Access protected route without JWT → 401 error

**Course Browser:**
- [ ] List all departments → 3 departments returned
- [ ] List programs for CSIE → 5 programs
- [ ] List courses for CSIE_FUND → 9 courses with bilingual names
- [ ] Get course details → includes credits, year, semester

**Academic Progress:**
- [ ] Enroll in a program → enrollment created
- [ ] Duplicate enrollment in same program → 409 conflict
- [ ] Mark courses as completed → completion records created
- [ ] Get progress → correct credit count and percentage
- [ ] Remove completion → progress recalculated

**Community Board:**
- [ ] Create post with anonymity ON → author hidden in response
- [ ] Create post with anonymity OFF → author shown
- [ ] Add threaded reply → parent_comment_id set correctly
- [ ] Upvote a post → vote count incremented
- [ ] Vote twice on same post → 409 conflict
- [ ] Soft-delete post → `is_deleted = true`, not removed from DB

**Course Reviews:**
- [ ] Write a review → ratings stored (1-5 each)
- [ ] Write second review for same course → 409 conflict
- [ ] List reviews → average ratings computed

**Bilingual:**
- [ ] Set language to ZH → all responses include Chinese names
- [ ] Set language to EN → all responses include English names
- [ ] Category names bilingual in listing

---

## Submission Checklist

Per the [Term Project Guide](docs/15TermProjectGuide.pdf):

- [ ] **Source code**: Backend (Go) + Frontend (React) in this repo
- [ ] **Data files**: `data/ndhu_curricula.json`, `data/seed.sql`
- [ ] **Resources**: `docs/schema.sql` (DDL), Docker configs
- [ ] **Test cases**: `test/` directory with API tests
- [ ] **README**: This file — setup, architecture, API docs
- [ ] **Final Report (PDF)**: Requirement analysis → ER → Schema → Normalization → App design → Testing → Deployment
- [ ] **Demo Video (≤ 10 min)**: Walkthrough of all features
- [ ] **Docker one-command setup**: `docker compose up --build`

---

## Development Timeline

| Phase                     | Tasks                                             | Status     |
|---------------------------|---------------------------------------------------|------------|
| 1. Design                 | ER diagram, schema, normalization, API design      | ✅ Done    |
| 2. Data Collection        | NDHU curricula for 3 departments (147 courses)     | ✅ Done    |
| 3. Backend Implementation | Go API, authentication, all CRUD endpoints         | 🔲 Next   |
| 4. Frontend Implementation| React SPA, i18n, all pages                         | 🔲 Pending |
| 5. Docker & Deployment    | Compose file, Dockerfiles, Pi setup                | 🔲 Pending |
| 6. Testing                | API tests, edge cases, bilingual verification      | 🔲 Pending |
| 7. Report & Demo          | PDF report, ≤10 min demo video                     | 🔲 Pending |

---

## License

Academic project — National Dong Hwa University, Fall 2026.
