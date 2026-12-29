# Demo Video Script — NDHU Student Hub

Target length: **9½ minutes** (the limit is 10). Each section has a time budget, what to show,
and what to say. Lines in quotes are a suggested script; say them in your own words, since reading
word for word sounds stiff. Timestamps are cumulative.

---

## Before you press record

### 1. Reset and load demo data (5 minutes, once)

```bash
cd ~/Dev/Senior/ndhu-course-system
export PATH="/opt/homebrew/opt/postgresql@16/bin:$PATH"
dropdb --if-exists ndhu_student_hub && DB_USER=hsley13 scripts/seed.sh

# terminal 1
cd backend && make run
# terminal 2
cd frontend && npm run dev
# terminal 3: demo accounts and posts (needs the backend running)
PSQL="psql ndhu_student_hub" scripts/demo_data.sh
```

Or with Docker instead (no local Postgres needed; the psql segment then uses
`docker compose exec db psql -U postgres ndhu_student_hub`):

```bash
docker compose down -v && docker compose up -d --build
API=http://localhost:5173/api/v1 \
PSQL="docker compose exec -T db psql -U postgres ndhu_student_hub" scripts/demo_data.sh
```

Accounts (password `demo-password` for all):

| Who | Email | Role in the demo |
|---|---|---|
| **alice** | `411321001@gms.ndhu.edu.tw` | 3rd-year CSIE (entered 113), already on the Multimedia track |
| **ben** | `411521001@gms.ndhu.edu.tw` | CSIE freshman (entered 115), no track yet |
| **mod** | `611321001@gms.ndhu.edu.tw` | Master's student and moderator |

### 2. Prepare the screen
- [ ] Three browser windows, each logged in as one user: a normal window (alice), a private
      window (ben), and a second browser or profile (mod). Switching windows beats logging out on camera.
- [ ] Browser zoom at **125%** so text is readable in the video. Hide the bookmarks bar and close other tabs.
- [ ] Have a **photo** (JPEG/PNG, e.g. a campus picture) on the desktop for the upload.
- [ ] Open `docs/report/report.pdf` at **page 3** (Fig. 1, the ER diagram), and build it first with `docs/report/build.sh`.
- [ ] Open a terminal with `psql ndhu_student_hub`, font size 16+, and the SQL from section 7 ready to paste.
- [ ] Turn on Do Not Disturb. Close Slack, LINE and mail.
- [ ] Record at 1080p (QuickTime: File → New Screen Recording, or OBS). Do a 10-second test and listen back to the mic.

### 3. Tips for a strong recording
- **Record section by section**, then join the clips. A mistake costs you one section, not the whole video.
- **Speak slower than feels natural**, and pause for one beat after each click so the viewer can see the result.
- **Narrate the *why*, not the click.** "I'm clicking Save" is wasted time; "saving is idempotent, so double-clicking can't create two rows" earns marks.
- **Show the database, not just the UI.** The course is Database Systems, so the psql segment (section 7) is your strongest part. Don't cut it.
- **Never type passwords on camera.** Use the logged-in windows.
- **Pre-type long text** in a notes app and paste it, rather than typing slowly on camera.
- If something fails live, **don't apologise at length**: cut it, or say "let me retry" and move on.
- End **before** 10:00. Aim for 9:30 to leave a margin.

---

## The script

### 0:00 – 0:30 · Hook and introduction
**Show:** the home page (alice's window).

> "Hi, I'm Sley Hortès, student 411221407, and this is NDHU Student Hub, my Database Systems
> term project. NDHU students track their degree with PDFs and spreadsheets, and talk about
> courses on forums that know nothing about the real catalog. This app puts all of that in one
> relational database: the curriculum, your progress, course reviews, and a campus community. It's
> bilingual" — *click 中文, then back* — "and the main idea of the project is that the
> database itself is the authority on what's correct."

### 0:30 – 1:30 · The design in one picture
**Show:** the report PDF, page 3, the ER diagram (Fig. 1). Point with the cursor as you talk.

> "Here's the ER design: 18 relations, all in Boyce–Codd Normal Form. On the left is the
> academic side: departments, programs, courses, and a recursive *requires* relationship for
> prerequisites. On the right is the community: posts, comments with threaded replies, hashtags,
> reposts, and media. User is the hub.
>
> Three things are deliberately **not** stored, because they can be derived: which courses are
> equivalent, which is a view; a student's progress percentage, computed per query; and a
> student's degree and entry year, which are generated columns computed from the email. Storing
> them would create update anomalies. The rules that span several rows are enforced by
> constraints and triggers, and I'll show those in the database at the end."

### 1:30 – 2:30 · Registration and error detection
**Show:** log out in a fresh private window → **Sign up**.

1. Type `chen.wei@gms.ndhu.edu.tw` in **Student email**.
   > "Only students can register. At NDHU a student's email *is* their student ID, nine
   > characters. A professor's address like this one is rejected, here in the form and again by a
   > CHECK constraint in the database."
2. Type `411221407@gms.ndhu.edu.tw` (your own ID). Point at the "✓ Bachelor's · entered 112" hint and the Department field filling itself.
   > "From the ID the app knows I'm a bachelor's student who entered in 112, in CSIE, which is
   > department code 21. The database stores degree and entry year as generated columns, so
   > they can never contradict the email."
3. Try to register `411321001@gms.ndhu.edu.tw` (alice's email) → conflict error.
   > "Duplicate emails are a UNIQUE violation; the API turns the database error into a clear message."
4. On **Log in**, use a wrong password → error, then cancel.
   > "Wrong passwords get a 401. Passwords are hashed with bcrypt, and login is rate-limited."

### 2:30 – 4:15 · Academic progress (CRUD on enrollments and completions)
**Ben's window → My Progress.**
> "Ben is a freshman. When he signed up, the app automatically followed his department's three
> core programs. In the first two years you only take required courses, so the **elective track
> can be chosen later**."

Point at **Elective track: Not chosen yet**, then open the dropdown.
> "And it only offers the tracks of *his* curriculum. Students who entered in 114 or later have one
> track, IT and Intelligent Systems. The older two aren't offered."

Open **Add another program**, pick CSIE: the old tracks show "(not offered to your year)".

**Alice's window → My Progress.**
> "Alice entered in 113, so she had a choice of two tracks and picked Multimedia. What if she
> tries to add the Network track too?"

**Add another program** → CSIE → *Network and System* → **Enroll** → red error *"already following
the Multimedia and Intelligent Computing track"*.
> "That message comes from a database trigger, not from JavaScript. It also locks Alice's row,
> because two requests at the same moment could each see 'no other track' and both succeed.
> That's the write-skew anomaly from the course; the report shows the experiment in Section VII."

Scroll the program cards: mark a course **Completed** from the dropdown (update), then show **What
can I take next?**
> "Marking a course updates progress immediately. The planner is relational division: a course is
> eligible when there's no prerequisite you haven't done."

Set *Algorithm Design and Analysis* to **Planned** → a **Prerequisite warning** appears.
> "She planned Algorithms but hasn't finished Data Structures, so she gets a warning."

Click the **Graduation audit** tab.
> "The audit uses set difference: required courses EXCEPT completed ones. Courses shared by two
> programs are grouped by equivalence class and counted once."

**Courses** → search `algoritm` (typo) → open *Algorithm Design and Analysis*.
> "Search tolerates typos using trigram similarity. The prerequisite chain comes from a recursive
> query: Data Structures, then Programming II, then Programming I."

### 4:15 – 6:15 · Community board (CRUD on posts)
**Alice → Community → + New post.** Category *Campus Life*, title `Sunset at Qixingtan`, body:
`Worth the bike ride **#花蓮美食** isn't the only reason to go out #sunset` → **Preview** → **📷 Photo /
video** (upload your photo) → **Publish**.
> "Posts support Markdown, photos and videos. The upload is checked by its *content*, not its
> file name, so a renamed program can't pass as a JPEG. The post, its hashtags and its photo are
> saved in **one transaction**: all or nothing."

Click the **#sunset** hashtag → the filtered board; point at **Trending this week**.

**Ben's window:** open the post → **♥** like, click it twice quickly, then **🔁** repost with a comment
`Need to go!`, then write a comment.
> "Likes are idempotent. The primary key plus ON CONFLICT DO NOTHING means even a double click
> can't create two likes. A repost points to the original; reposting a repost points to the original too."

**Edit** the comment (update), then **Delete** it (delete).
> "If a comment has replies, deleting it leaves a placeholder so the thread doesn't break."

Search the board: `期中考` → alice's Data Structures post (highlighted); then `lists`.
> "Chinese has no spaces between words, so word-based full-text search can't split it. A trigram
> index handles Chinese substrings, while 'lists' finds 'linked list' through English stemming.
> One query combines both, ranked by relevance."

Quick: **+ New category** → `Basketball` → **Create**. Then try `basketball` → *already exists*.
> "Students can create categories. Names are unique ignoring case, using a unique index on lower(name)."

### 6:15 – 7:00 · Moderation
**Ben:** on mod's welcome post (or any post), **Report** → *Spam* → submit.
**Mod's window → Moderation:** show the grouped report with the reasons and the real author.
> "Reports are grouped per post with GROUP BY. Moderators see the real author even of anonymous
> posts; that's why the schema keeps the author ID on anonymous content."

Click **Dismiss** (or **Remove** on a post you created for this).
> "One transaction closes every pending report on it. If two moderators click at the same time,
> the second one finds nothing pending, so nothing is applied twice."

### 7:00 – 8:45 · Under the hood: the database (your strongest section)
**Terminal with psql.** Paste one block at a time and comment on each result.

```sql
-- 1. Generated columns: degree and entry year computed from the email
SELECT username, email, degree_level, entry_year FROM "user";

-- 2. The equivalence view: this very course in the catalog, twice
SELECT c.course_code, c.name_zh, e.course_code AS same_course_as
FROM course_equivalence q
JOIN course c ON c.course_id = q.course_id
JOIN course e ON e.course_id = q.equivalent_course_id
WHERE c.course_code = 'CSIE_I102' AND e.course_id <> c.course_id;

-- 3. Recursive query: the full prerequisite chain of Algorithms
WITH RECURSIVE chain(course_id, depth) AS (
  SELECT prereq_course_id, 1 FROM course_prerequisite
  WHERE course_id = (SELECT course_id FROM course WHERE course_code = 'CSIE_203')
  UNION ALL
  SELECT cp.prereq_course_id, chain.depth + 1
  FROM course_prerequisite cp JOIN chain ON cp.course_id = chain.course_id)
SELECT c.course_code, c.name_en, depth FROM chain JOIN course c USING (course_id);

-- 4. The cycle trigger: make Programming I require Algorithms -> rejected
INSERT INTO course_prerequisite (course_id, prereq_course_id)
SELECT c.course_id, p.course_id FROM course c, course p
WHERE c.course_code = 'CSIE_101' AND p.course_code = 'CSIE_203';

-- 5. The search index at scale: add 20,000 posts in a transaction,
--    look at the plan, then roll everything back (takes ~2 seconds)
BEGIN;
INSERT INTO post (user_id, category_id, title, body)
SELECT 1, 1 + i % 6, 'Filler post ' || i, 'Body text ' || i || ' about ' || md5(i::text)
FROM generate_series(1, 20000) AS i;
SELECT gin_clean_pending_list('idx_post_trgm'::regclass);
ANALYZE post;
EXPLAIN ANALYZE SELECT post_id FROM post
WHERE (title || ' ' || body) ILIKE '%期中考%' AND is_deleted = false;
ROLLBACK;
```

What to say:
1. > "Degree and entry year are generated from the email by the database itself."
2. > "Here's a fun one: CSIE30600, Database Systems, the course this project is for, is in the
   > catalog twice, in two tracks. The equivalence view links them, so completing one counts for both."
3. > "A recursive CTE computes the transitive closure: three levels of prerequisites in one query."
4. > "And if someone tries to create a cycle, the trigger runs the same kind of reachability query
   > and rejects it. Courses can't end up requiring themselves."
5. > "To show the search index working, I insert 20,000 posts inside a transaction. The plan is
   > a Bitmap Index Scan on the trigram index: it finds the one Chinese post among 20,000 in a few
   > hundredths of a millisecond. Then ROLLBACK, and the data is gone. That's atomicity. On 100,000
   > posts, the report measures the indexes as up to 121 times faster than a sequential scan."

**Optional (10 s):** run `cd backend && go test ./...` and show the `ok` lines.
> "There are 123 backend test cases running against a real PostgreSQL, plus 92 frontend tests."

### 8:45 – 9:30 · Deployment and close
**Show:** `docker-compose.yml` in the editor (or `docker compose ps` if you ran it).
> "It all deploys with one command, docker compose up: PostgreSQL, the Go API and nginx, with
> volumes for the data and the uploads. The schema and seed data load automatically on first
> start, and the same setup runs on any machine with Docker, including ARM ones like this Mac.
>
> To sum up: the project covers the full cycle, from requirements and ER design through
> normalization, implementation, testing and deployment, with the database enforcing the rules.
> Thanks for watching."

---

## Requirement checklist (make sure each one is visible in the video)

| Project guide requirement | Where in the video |
|---|---|
| User registration, username/password login | 1:30 |
| Error detection | 1:30 (invalid/duplicate email, wrong password), 2:30 (track rule), 4:15 (duplicate category), 7:00 (cycle) |
| Create / insert | sign-up, enroll, post, comment, like, repost, category, report |
| Update | completion status, edit comment, moderation decision |
| Delete | delete comment, (un)like |
| Query | catalog search, planner, audit, board search, psql queries |
| Requirements → ER → schema → normalization | 0:30 (ER diagram), report |
| Testing | 7:00 (test run), report Section IX |
| Deployment | 8:45 |
