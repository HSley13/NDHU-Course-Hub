# NDHU Student Hub · 東華學生中心

**Your degree, your courses and your campus community, in one place.**
A bilingual (English / 中文) platform for National Dong Hwa University students: browse the official
curricula, track your progress toward graduation, read honest course reviews, and talk with classmates.

![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-18-61DAFB?logo=react&logoColor=black)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)
![Tests](https://img.shields.io/badge/tests-215%20passing-2EA44F)

![Community board](docs/screenshots/board.png)

---

## Why

NDHU students plan their degree from PDFs and spreadsheets, and discuss courses on forums that know
nothing about the real catalog. NDHU Student Hub links everything to the same course records: a review,
a discussion and a planned course all point to the course you'll actually take. And because the rules
live in the database itself, the data stays correct no matter how it is written.

## Features

| | |
|---|---|
| 🎓 **Course catalog** | 207 courses from 13 programs in CSIE, Finance and Business Management, with filters, bilingual names and typo-tolerant search. |
| 📊 **Progress & graduation audit** | Required programs are followed at sign-up, and you pick your elective track later from the tracks offered to your cohort. See credits per program, the courses you're still missing, and what you can take next. |
| 🔗 **Prerequisite chains** | Every course shows what it requires and what it unlocks. Planned courses whose prerequisites aren't done get a warning. |
| ⭐ **Course reviews** | Overall, difficulty and workload ratings; one review per course, optionally anonymous. |
| 💬 **Community board** | Markdown posts with photos and videos, threaded comments, likes, reposts, hashtags with weekly trends, saved posts, student-created categories and per-post anonymity. |
| 🔎 **Search that understands Chinese** | English stemming (*studying* → *study*), Chinese substrings (`期中考`) and typos (*algoritm*), ranked by relevance. |
| 🛡️ **Moderation** | Reports are grouped per post in a moderator queue; removing or dismissing a post closes all its reports at once. |
| 🌐 **Bilingual, light & dark** | Switch the whole interface between English and 中文, in a system, light or dark theme. |
| 🔒 **Students only** | Sign-up requires a student ID email (`411221407@gms.ndhu.edu.tw`). Degree, entry year and department are derived from the ID. |

## Screenshots

| Course page with reviews and prerequisites | Graduation audit |
|---|---|
| ![Course detail](docs/screenshots/course.png) | ![Graduation audit](docs/screenshots/audit.png) |
| **Catalog in 中文, dark theme** | **Student-only sign-up** |
| ![Course catalog in Chinese, dark theme](docs/screenshots/courses-zh-dark.png) | ![Sign-up](docs/screenshots/register.png) |

<details>
<summary>Moderation queue</summary>

![Moderation queue](docs/screenshots/moderation.png)
</details>

---

## Quick start

All you need is Docker. One command builds and starts PostgreSQL, the Go API and the web client. The
schema and catalog load automatically on first start.

```bash
git clone <repo-url> && cd ndhu-course-system
docker compose up --build
```

Open **http://localhost:5173**. To add demo accounts and posts (password `demo-password` for all):

```bash
API=http://localhost:5173/api/v1 \
PSQL="docker compose exec -T db psql -U postgres ndhu_student_hub" scripts/demo_data.sh
```

| Account | Email | |
|---|---|---|
| alice | `411321001@gms.ndhu.edu.tw` | 3rd-year CSIE student on the Multimedia track |
| ben | `411521001@gms.ndhu.edu.tw` | CSIE freshman, no track yet |
| mod | `611321001@gms.ndhu.edu.tw` | Master's student and moderator |

`docker compose down` stops the stack while keeping the data; add `-v` to start over from an empty database.

<details>
<summary>macOS without Docker Desktop</summary>

```bash
brew install docker docker-compose docker-buildx colima
colima start --cpu 4 --memory 6 --disk 20 --vm-type vz
# Once: add "cliPluginsExtraDirs": ["/opt/homebrew/lib/docker/cli-plugins"] to ~/.docker/config.json
```
</details>

<details>
<summary>Deploying for others to use</summary>

Copy [`.env.example`](.env.example) to `.env` and set `ENV=production`, a random `JWT_SECRET`
(`openssl rand -hex 32`), a `DB_PASSWORD` (before the first start) and the public `FRONTEND_URL`.
In production mode, the API refuses to start with the default secret. The same compose file builds
on ARM64 machines too.
</details>

## Development

Needs Go 1.22+, Node.js 22.12+ and PostgreSQL 16.

```bash
scripts/seed.sh                                     # create and load the database (DB_* variables)
cd backend && cp .env.example .env && make run      # API on :8080
cd frontend && npm install && npm run dev           # client on :5173, proxies /api to :8080
```

```bash
cd backend && make test       # 123 cases: unit + end-to-end API tests on a real, embedded PostgreSQL
cd frontend && npm test       # 92 Vitest tests
```

The API tests start a throwaway PostgreSQL, so no setup is needed. They load the same `schema.sql`
and seed files as the Docker deployment and drive the real HTTP router. Nothing is mocked.

## How it works

```
Browser (React SPA) ──► nginx ──/api──► Go API (chi, pgx) ──► PostgreSQL 16
                          static files        │
                                              └──► media storage (disk; S3-ready interface)
```

The schema does the heavy lifting: **18 relations in BCNF**, with constraints and triggers enforcing the
business rules.

- **Generated columns** derive degree and entry year from the student email, so they can never contradict it.
- **A trigger with a row lock** enforces "one elective track, from your cohort" and prevents write skew under concurrency.
- **Recursive CTEs** compute prerequisite chains, and a trigger uses the same reachability check to reject cycles.
- **Set operations** answer the audit (`required EXCEPT completed`) and the planner (relational division).
- **A view** links the same course listed in two programs, so completing one counts for both.
- **GIN indexes** (full-text and trigram) combine into one search predicate. On 100,000 posts, selective
  queries run up to **121× faster** than a sequential scan.

The [report](docs/report/) explains each of these in depth.

| Layer | Technology |
|---|---|
| Client | React 18, Vite, Tailwind CSS v4, react-i18next |
| API | Go 1.22, chi, pgx, bcrypt, JWT in `HttpOnly` cookies |
| Database | PostgreSQL 16 (pg_trgm, PL/pgSQL triggers, recursive CTEs) |
| Deployment | Docker Compose: postgres, Go binary in a minimal image, nginx |

## Documentation

| | |
|---|---|
| [`docs/report/`](docs/report/) | Final report (IEEE format): design, algorithms, testing, evaluation. Build with `docs/report/build.sh`. |
| [`docs/API.md`](docs/API.md) | All 61 REST routes, request rules and response conventions |
| [`docs/er_design.md`](docs/er_design.md) · [`docs/normalization_analysis.md`](docs/normalization_analysis.md) | ER design and BCNF analysis |
| [`docs/schema.sql`](docs/schema.sql) | Complete DDL: tables, constraints, indexes, triggers, view |
| [`data/`](data/) | Curriculum data, seed script and curated prerequisites (not an official NDHU list) |
| [`docs/DEMO_SCRIPT.md`](docs/DEMO_SCRIPT.md) | Timed script for the demo video |

```
backend/    Go API: cmd/server, internal/{config,database,handler,middleware,model,router,storage}
frontend/   React client: src/{pages,components,utils,i18n,styles,test}
docs/       report, API reference, schema and design documents, screenshots
data/       curricula and seed SQL
docker/     Dockerfiles and nginx config
scripts/    seed, demo data and backup scripts
```

---

<sub>Database Systems (CSIE30600) term project, National Dong Hwa University, Fall 2026, by
Sley Hortès (洪士奕, 411221407). Curriculum data comes from NDHU's official department pages.</sub>
