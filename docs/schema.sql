-- =============================================================
-- NDHU Student Hub — PostgreSQL Schema
-- =============================================================
-- This schema implements the ER design for the NDHU Student Hub,
-- a bilingual campus community platform with course browsing,
-- anonymous posting, voting, moderation, and academic progress
-- tracking.
-- =============================================================

-- Trigram matching for fuzzy (typo-tolerant) and Chinese substring search.
-- Ships with PostgreSQL as a contrib extension.
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- =====================
-- 1. DEPARTMENT
-- =====================
-- Pre-loaded with curriculum data (CSIE, Finance, Business Management).
-- department_id is a human-readable VARCHAR code, not a serial,
-- because departments have stable abbreviations (e.g., 'CSIE').
-- student_id_code: the 2-character 系所代碼 in digits 5-6 of a student ID
--   (教務處 113學年度系所代碼表: CSIE 21, BM 32, FIN 36). Some departments
--   use a letter (e.g. 3B), so it is text, not a number.
CREATE TABLE department (
    department_id   VARCHAR(10)     PRIMARY KEY,
    name_en         VARCHAR(200)    NOT NULL,
    name_zh         VARCHAR(200)    NOT NULL,
    college_en      VARCHAR(200)    NOT NULL,
    college_zh      VARCHAR(200)    NOT NULL,
    student_id_code CHAR(2)         UNIQUE
);

-- =====================
-- 2. PROGRAM
-- =====================
-- A program is a grouping of courses within a department.
-- program_type distinguishes required core programs from elective tracks.
-- Example: CSIE has "Fundamental Program" (required) and
--          "Multimedia & Intelligent Computing" (elective_track).
-- offered_from / offered_until: the entry years (民國, inclusive) whose
--   students may choose this program; NULL means no bound. Curricula
--   change by cohort: CSIE students who entered up to 113 choose between
--   two tracks, those from 114 on get the new IT & Intelligent Systems one.
CREATE TYPE program_type_enum AS ENUM ('required', 'elective_track');

CREATE TABLE program (
    program_id      VARCHAR(20)         PRIMARY KEY,
    department_id   VARCHAR(10)         NOT NULL REFERENCES department(department_id) ON DELETE CASCADE,
    name_en         VARCHAR(200)        NOT NULL,
    name_zh         VARCHAR(200)        NOT NULL,
    required_credits INT               NOT NULL CHECK (required_credits >= 0),
    program_type    program_type_enum   NOT NULL,
    offered_from    INT,
    offered_until   INT,
    CHECK (offered_from <= offered_until)
);

-- =====================
-- 3. COURSE
-- =====================
-- Each course belongs to exactly one program.
-- course_code is a unique human-readable identifier (e.g., 'CS_301').
-- typical_year and typical_semester indicate when students usually take it.
-- required_in_track: whether this course is mandatory within its program.
CREATE TABLE course (
    course_id           SERIAL          PRIMARY KEY,
    course_code         VARCHAR(20)     NOT NULL UNIQUE,
    program_id          VARCHAR(20)     NOT NULL REFERENCES program(program_id) ON DELETE CASCADE,
    name_en             VARCHAR(200)    NOT NULL,
    name_zh             VARCHAR(200)    NOT NULL,
    credits             INT             NOT NULL CHECK (credits > 0),
    typical_year        INT             CHECK (typical_year BETWEEN 1 AND 6),
    typical_semester    INT             CHECK (typical_semester BETWEEN 1 AND 2),
    required_in_track   BOOLEAN         NOT NULL DEFAULT TRUE
);

-- =====================
-- 4. USER
-- =====================
-- Only students can register. A student's school email is their student
-- ID: 學號@gms.ndhu.edu.tw, a 9-character ID laid out as
--   digit 1     degree: 4 bachelor, 6 master, 8 PhD
--   digits 2-4  entry year (民國, e.g. 113)
--   digits 5-6  department code (department.student_id_code)
--   digit 7     class/group within the department
--   digits 8-9  serial number
-- Staff addresses (names, not IDs) fail the CHECK.
-- degree_level and entry_year are GENERATED from the email, so they can
-- never disagree with it; both depend only on email, a candidate key.
-- preferred_language controls the UI language for this user.
-- display_name is what shows on posts (when not anonymous).
-- is_moderator: may review the report queue and remove reported content.
--   There is no sign-up path to it; grant it with
--   UPDATE "user" SET is_moderator = TRUE WHERE username = '...';
CREATE TYPE language_enum AS ENUM ('en', 'zh');
CREATE TYPE degree_enum AS ENUM ('bachelor', 'master', 'phd');

CREATE TABLE "user" (
    user_id             SERIAL          PRIMARY KEY,
    email               VARCHAR(255)    NOT NULL UNIQUE
                                        CHECK (email ~ '^[468][0-9]{3}[0-9a-z]{2}[0-9]{3}@gms\.ndhu\.edu\.tw$'),
    username            VARCHAR(50)     NOT NULL UNIQUE,
    password_hash       VARCHAR(255)    NOT NULL,
    display_name        VARCHAR(100)    NOT NULL,
    department_id       VARCHAR(10)     REFERENCES department(department_id) ON DELETE SET NULL,
    year_of_study       INT             CHECK (year_of_study BETWEEN 1 AND 6),
    preferred_language  language_enum   NOT NULL DEFAULT 'en',
    created_at          TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_active           BOOLEAN         NOT NULL DEFAULT TRUE,
    is_moderator        BOOLEAN         NOT NULL DEFAULT FALSE,
    degree_level        degree_enum     GENERATED ALWAYS AS (
                            CASE left(email, 1)
                                WHEN '4' THEN 'bachelor'::degree_enum
                                WHEN '6' THEN 'master'::degree_enum
                                ELSE 'phd'::degree_enum
                            END) STORED,
    entry_year          INT             GENERATED ALWAYS AS (substring(email, 2, 3)::int) STORED
);

-- =====================
-- 5. CATEGORY
-- =====================
-- Community board categories: Campus Life, Hualien Tips, Q&A, Confessions, etc.
-- Bilingual names and descriptions for the UI language toggle.
-- icon: a string identifier (e.g., 'campus', 'food') for the frontend.
-- Students can create categories too: created_by is the creator (NULL for
-- the built-in ones, or if the creator's account was deleted). Names are
-- unique ignoring case, in each language (expression indexes below), so
-- "Basketball" and "basketball" can't both exist.
CREATE TABLE category (
    category_id     SERIAL          PRIMARY KEY,
    name_en         VARCHAR(100)    NOT NULL CHECK (btrim(name_en) <> ''),
    name_zh         VARCHAR(100)    NOT NULL CHECK (btrim(name_zh) <> ''),
    description_en  TEXT,
    description_zh  TEXT,
    icon            VARCHAR(50),
    created_by      INT             REFERENCES "user"(user_id) ON DELETE SET NULL,
    created_at      TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX idx_category_name_en ON category (lower(name_en));
CREATE UNIQUE INDEX idx_category_name_zh ON category (lower(name_zh));

-- =====================
-- 6. POST
-- =====================
-- A post belongs to a category and optionally to a course.
-- is_anonymous: when TRUE, the author's identity is hidden from display
--   but user_id is still stored for moderation purposes.
-- is_deleted: soft delete — the row stays for FK integrity but is hidden.
-- language: which language the post was written in.
-- repost_of_id: set when this post is a repost (with an optional comment in
--   body) of another post. It always points at the original, never at
--   another repost. Reposts may have an empty title; other posts may not.
CREATE TABLE post (
    post_id         SERIAL          PRIMARY KEY,
    user_id         INT             NOT NULL REFERENCES "user"(user_id) ON DELETE CASCADE,
    category_id     INT             NOT NULL REFERENCES category(category_id) ON DELETE RESTRICT,
    course_id       INT             REFERENCES course(course_id) ON DELETE SET NULL,
    title           VARCHAR(300)    NOT NULL,
    body            TEXT            NOT NULL,
    is_anonymous    BOOLEAN         NOT NULL DEFAULT FALSE,
    language        language_enum   NOT NULL DEFAULT 'en',
    created_at      TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted      BOOLEAN         NOT NULL DEFAULT FALSE,
    repost_of_id    INT             REFERENCES post(post_id) ON DELETE SET NULL,
    CHECK (repost_of_id <> post_id),
    CHECK (repost_of_id IS NOT NULL OR btrim(title) <> '')
);

-- One live repost per student per original (deleting it allows reposting
-- again). Also serves "how many reposts does this post have?".
CREATE UNIQUE INDEX idx_post_one_repost ON post(repost_of_id, user_id)
    WHERE repost_of_id IS NOT NULL AND is_deleted = FALSE;

-- =====================
-- 7. COMMENT
-- =====================
-- Comments belong to a post. Threaded replies use the self-referencing FK
-- parent_comment_id: NULL means top-level comment, non-NULL means reply.
-- Same anonymity and soft-delete pattern as posts.
CREATE TABLE comment (
    comment_id          SERIAL      PRIMARY KEY,
    post_id             INT         NOT NULL REFERENCES post(post_id) ON DELETE CASCADE,
    user_id             INT         NOT NULL REFERENCES "user"(user_id) ON DELETE CASCADE,
    parent_comment_id   INT         REFERENCES comment(comment_id) ON DELETE CASCADE,
    body                TEXT        NOT NULL,
    is_anonymous        BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at          TIMESTAMP   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMP   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_deleted          BOOLEAN     NOT NULL DEFAULT FALSE
);

-- =====================
-- 8. CONTENT_LIKE
-- =====================
-- Instagram-style likes (♥) on posts and comments. Polymorphic:
-- target_type tells whether target_id is a post_id or a comment_id, so
-- one table serves both. The composite PRIMARY KEY allows one like per
-- user per target, so liking twice is a no-op; there is no surrogate id.
-- ("like" is an SQL keyword, hence the name.)
CREATE TYPE like_target_enum AS ENUM ('post', 'comment');

CREATE TABLE content_like (
    user_id         INT                 NOT NULL REFERENCES "user"(user_id) ON DELETE CASCADE,
    target_type     like_target_enum    NOT NULL,
    target_id       INT                 NOT NULL,
    created_at      TIMESTAMP           NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, target_type, target_id)
);

-- =====================
-- 9. COURSE_REVIEW
-- =====================
-- Structured reviews with numeric ratings for overall, difficulty, workload.
-- One review per student per course (enforced by UNIQUE constraint).
CREATE TABLE course_review (
    review_id       SERIAL      PRIMARY KEY,
    course_id       INT         NOT NULL REFERENCES course(course_id) ON DELETE CASCADE,
    user_id         INT         NOT NULL REFERENCES "user"(user_id) ON DELETE CASCADE,
    rating          INT         NOT NULL CHECK (rating BETWEEN 1 AND 5),
    difficulty      INT         NOT NULL CHECK (difficulty BETWEEN 1 AND 5),
    workload        INT         NOT NULL CHECK (workload BETWEEN 1 AND 5),
    body            TEXT,
    is_anonymous    BOOLEAN     NOT NULL DEFAULT FALSE,
    semester_taken  VARCHAR(20),
    grade_received  VARCHAR(5),
    created_at      TIMESTAMP   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, course_id)
);

-- =====================
-- 10. REPORT
-- =====================
-- Users can report posts, comments, or reviews for moderation.
-- Polymorphic target pattern (same as content_like).
-- resolved_by: the moderator who closed the report (NULL while pending,
--   or if that moderator's account was later deleted).
-- The CHECK keeps status and resolved_at consistent: a report has a
-- resolution time exactly when it is resolved or dismissed.
CREATE TYPE report_target_enum AS ENUM ('post', 'comment', 'review');
CREATE TYPE report_reason_enum AS ENUM (
    'spam',
    'harassment',
    'inappropriate_content',
    'misinformation',
    'off_topic',
    'other'
);
CREATE TYPE report_status_enum AS ENUM ('pending', 'reviewed', 'resolved', 'dismissed');

CREATE TABLE report (
    report_id       SERIAL              PRIMARY KEY,
    reporter_id     INT                 NOT NULL REFERENCES "user"(user_id) ON DELETE CASCADE,
    target_type     report_target_enum  NOT NULL,
    target_id       INT                 NOT NULL,
    reason          report_reason_enum  NOT NULL,
    description     TEXT,
    status          report_status_enum  NOT NULL DEFAULT 'pending',
    created_at      TIMESTAMP           NOT NULL DEFAULT CURRENT_TIMESTAMP,
    resolved_at     TIMESTAMP,
    resolved_by     INT                 REFERENCES "user"(user_id) ON DELETE SET NULL,
    CHECK ((status IN ('resolved', 'dismissed')) = (resolved_at IS NOT NULL))
);

-- =====================
-- 11. USER_ENROLLMENT ★ NEW
-- =====================
-- Tracks which program(s) a student is following.
-- A user can be enrolled in multiple programs simultaneously
-- (e.g., CSIE Fundamental + Multimedia track).
-- This powers the academic progress dashboard.
--
-- Track rules (trigger below). Every department's curriculum is: its
-- required programs plus ONE elective track (or a minor elsewhere), so a
-- student may follow at most one elective track per department, and only
-- a track offered to their entry year. Students usually pick it in year 3;
-- until then they follow just the required programs.
CREATE TABLE user_enrollment (
    enrollment_id   SERIAL      PRIMARY KEY,
    user_id         INT         NOT NULL REFERENCES "user"(user_id) ON DELETE CASCADE,
    program_id      VARCHAR(20) NOT NULL REFERENCES program(program_id) ON DELETE CASCADE,
    enrolled_at     TIMESTAMP   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    is_active       BOOLEAN     NOT NULL DEFAULT TRUE,
    UNIQUE (user_id, program_id)
);

-- A rule spanning several rows and tables (a student's other enrollments,
-- the program's department, the user's entry year) can't be a CHECK, so a
-- trigger enforces it. Locking the user's row first serializes concurrent
-- enrollments by the same student, so two requests can't each pick a
-- different track. Errors use SQLSTATE 23514 (check_violation); the HINT
-- tells the API which rule failed.
CREATE FUNCTION check_track_enrollment() RETURNS trigger AS $$
DECLARE
    prog    program%ROWTYPE;
    entry   INT;
    current VARCHAR(200);
BEGIN
    SELECT * INTO prog FROM program WHERE program_id = NEW.program_id;
    IF NOT FOUND OR prog.program_type <> 'elective_track' THEN
        RETURN NEW;  -- required programs are unrestricted; the FK reports unknown ones
    END IF;

    SELECT entry_year INTO entry FROM "user" WHERE user_id = NEW.user_id FOR UPDATE;

    IF entry < COALESCE(prog.offered_from, entry) OR entry > COALESCE(prog.offered_until, entry) THEN
        RAISE EXCEPTION 'the % track is not offered to students who entered in %', prog.name_en, entry
            USING ERRCODE = 'check_violation', HINT = 'track_not_offered';
    END IF;

    SELECT p.name_en INTO current
    FROM user_enrollment e
    JOIN program p ON p.program_id = e.program_id
    WHERE e.user_id = NEW.user_id
      AND e.program_id <> NEW.program_id
      AND p.department_id = prog.department_id
      AND p.program_type = 'elective_track';
    IF FOUND THEN
        RAISE EXCEPTION 'already following the % track; leave it before choosing another', current
            USING ERRCODE = 'check_violation', HINT = 'one_track';
    END IF;

    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_check_track_enrollment
    BEFORE INSERT OR UPDATE OF program_id, user_id ON user_enrollment
    FOR EACH ROW EXECUTE FUNCTION check_track_enrollment();

-- =====================
-- 12. COURSE_COMPLETION ★ NEW
-- =====================
-- Tracks a student's progress through individual courses.
-- status: 'completed' (passed), 'in_progress' (currently taking),
--         'planned' (intending to take in a future semester).
-- Combined with user_enrollment, the app computes:
--   - Total credits completed per program
--   - Percentage progress
--   - Remaining required courses
-- Progress percentage is calculated at query time, NOT stored,
-- to avoid stale data when courses are added/removed.
CREATE TYPE completion_status_enum AS ENUM ('completed', 'in_progress', 'planned');

CREATE TABLE course_completion (
    completion_id   SERIAL                  PRIMARY KEY,
    user_id         INT                     NOT NULL REFERENCES "user"(user_id) ON DELETE CASCADE,
    course_id       INT                     NOT NULL REFERENCES course(course_id) ON DELETE CASCADE,
    semester_taken  VARCHAR(20),
    grade           VARCHAR(5),
    status          completion_status_enum  NOT NULL DEFAULT 'completed',
    created_at      TIMESTAMP               NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (user_id, course_id)
);

-- =====================
-- 13. COURSE_PREREQUISITE
-- =====================
-- Many-to-many self-relationship on course: course_id requires
-- prereq_course_id to be completed first. The seed set is curated from
-- the course sequence (data/prerequisites.sql), not an official NDHU list.
CREATE TABLE course_prerequisite (
    course_id         INT NOT NULL REFERENCES course(course_id) ON DELETE CASCADE,
    prereq_course_id  INT NOT NULL REFERENCES course(course_id) ON DELETE CASCADE,
    PRIMARY KEY (course_id, prereq_course_id),
    CHECK (course_id <> prereq_course_id)   -- no course requires itself
);

-- A CHECK can only see one row, so longer cycles (A needs B, B needs A)
-- are rejected by a trigger that walks the existing chain with a
-- recursive query: if the new prerequisite (transitively) already requires
-- the course, inserting the edge would close a cycle.
CREATE FUNCTION prevent_prerequisite_cycle() RETURNS trigger AS $$
BEGIN
    IF EXISTS (
        WITH RECURSIVE chain(course_id) AS (
            SELECT NEW.prereq_course_id
            UNION
            SELECT cp.prereq_course_id
            FROM course_prerequisite cp
            JOIN chain ON cp.course_id = chain.course_id
        )
        SELECT 1 FROM chain WHERE course_id = NEW.course_id
    ) THEN
        RAISE EXCEPTION 'prerequisite cycle: course % would require itself', NEW.course_id
            USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_prerequisite_no_cycle
    BEFORE INSERT OR UPDATE ON course_prerequisite
    FOR EACH ROW EXECUTE FUNCTION prevent_prerequisite_cycle();

-- =====================
-- 14. BOOKMARK
-- =====================
-- A student saves a post to read later. M:N between user and post.
CREATE TABLE bookmark (
    user_id     INT         NOT NULL REFERENCES "user"(user_id) ON DELETE CASCADE,
    post_id     INT         NOT NULL REFERENCES post(post_id) ON DELETE CASCADE,
    created_at  TIMESTAMP   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, post_id)
);

-- =====================
-- 15. COURSE_FOLLOW
-- =====================
-- A student follows a course to see its new discussions and reviews in a
-- personal feed. M:N between user and course.
CREATE TABLE course_follow (
    user_id     INT         NOT NULL REFERENCES "user"(user_id) ON DELETE CASCADE,
    course_id   INT         NOT NULL REFERENCES course(course_id) ON DELETE CASCADE,
    created_at  TIMESTAMP   NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, course_id)
);

-- =====================
-- 16. HASHTAG / POST_HASHTAG
-- =====================
-- #tags written in a post's title or body (e.g. #期中考, #hualien).
-- Names are stored lowercase so #Hualien and #hualien are one tag.
-- post_hashtag is M:N between post and hashtag. It is derived from the
-- post text, kept in sync by the API in the same transaction that writes
-- the post, so it can't drift; it exists to make "posts tagged X" and
-- "trending tags" index lookups instead of text scans.
CREATE TABLE hashtag (
    tag_id      SERIAL      PRIMARY KEY,
    name        VARCHAR(50) NOT NULL UNIQUE CHECK (name <> '' AND name = lower(name))
);

CREATE TABLE post_hashtag (
    post_id     INT         NOT NULL REFERENCES post(post_id) ON DELETE CASCADE,
    tag_id      INT         NOT NULL REFERENCES hashtag(tag_id) ON DELETE CASCADE,
    PRIMARY KEY (post_id, tag_id)
);

-- =====================
-- 17. MEDIA
-- =====================
-- Photos and videos on posts and comments. The file lives in object
-- storage (a directory on the server for now, S3 later) under
-- storage_key, a random name; the row holds what the app needs to serve it.
-- An upload starts unattached (post_id and comment_id NULL) and is attached
-- when the post or comment is published; position orders a post's media.
-- Whether it is an image or a video follows from mime_type, so no separate
-- "kind" column is stored (it would be a transitive dependency).
CREATE TABLE media (
    media_id        SERIAL          PRIMARY KEY,
    uploader_id     INT             NOT NULL REFERENCES "user"(user_id) ON DELETE CASCADE,
    storage_key     VARCHAR(100)    NOT NULL UNIQUE,
    mime_type       VARCHAR(50)     NOT NULL
                    CHECK (mime_type IN ('image/jpeg', 'image/png', 'image/gif', 'image/webp',
                                         'video/mp4', 'video/webm')),
    size_bytes      INT             NOT NULL CHECK (size_bytes > 0),
    created_at      TIMESTAMP       NOT NULL DEFAULT CURRENT_TIMESTAMP,
    post_id         INT             REFERENCES post(post_id) ON DELETE CASCADE,
    comment_id      INT             REFERENCES comment(comment_id) ON DELETE CASCADE,
    position        SMALLINT        NOT NULL DEFAULT 0 CHECK (position >= 0),
    CHECK (post_id IS NULL OR comment_id IS NULL)   -- attached to at most one thing
);

-- =============================================================
-- INDEXES
-- =============================================================

-- Posts: list by category (the main community board view)
CREATE INDEX idx_post_category ON post(category_id, created_at DESC)
    WHERE is_deleted = FALSE;

-- Posts: list by course (course discussion view)
CREATE INDEX idx_post_course ON post(course_id, created_at DESC)
    WHERE course_id IS NOT NULL AND is_deleted = FALSE;

-- Posts: list by user (profile view)
CREATE INDEX idx_post_user ON post(user_id, created_at DESC);

-- Comments: list for a post (threaded view)
CREATE INDEX idx_comment_post ON comment(post_id, created_at ASC)
    WHERE is_deleted = FALSE;

-- Comments: find replies to a parent comment
CREATE INDEX idx_comment_parent ON comment(parent_comment_id)
    WHERE parent_comment_id IS NOT NULL;

-- Likes: count a post's or comment's likes (the PK starts with user_id,
-- which only helps "did I like this?")
CREATE INDEX idx_like_target ON content_like(target_type, target_id);

-- Course reviews: list all reviews for a course
CREATE INDEX idx_review_course ON course_review(course_id, created_at DESC);

-- Reports: list pending reports for moderation dashboard
CREATE INDEX idx_report_status ON report(status, created_at ASC)
    WHERE status = 'pending';

-- Reports: find the pending reports on one target (duplicate check when
-- filing, and closing them all at once when a moderator decides)
CREATE INDEX idx_report_pending_target ON report(target_type, target_id)
    WHERE status = 'pending';

-- Courses: look up by program (curriculum browser)
CREATE INDEX idx_course_program ON course(program_id, typical_year, typical_semester);

-- ★ Enrollments: look up all programs a user is enrolled in
CREATE INDEX idx_enrollment_user ON user_enrollment(user_id)
    WHERE is_active = TRUE;

-- ★ Course completions: look up all courses a user has completed/is taking
CREATE INDEX idx_completion_user ON course_completion(user_id, status);

-- ★ Course completions: check how many students completed a specific course
CREATE INDEX idx_completion_course ON course_completion(course_id);

-- Search: full-text index on posts, title weighted above body ('A' > 'B').
-- An expression index rather than a stored tsvector column, so the table
-- keeps no derived data (see normalization_analysis.md); queries must use
-- this exact expression to hit the index.
CREATE INDEX idx_post_fts ON post USING GIN (
    (setweight(to_tsvector('english', title), 'A') ||
     setweight(to_tsvector('english', body), 'B'))
) WHERE is_deleted = FALSE;

-- Search: trigram index for substring (ILIKE) and typo-tolerant matches.
-- Full-text search can't split unspaced Chinese, so CJK queries rely on it.
CREATE INDEX idx_post_trgm ON post USING GIN ((title || ' ' || body) gin_trgm_ops)
    WHERE is_deleted = FALSE;

-- Search: course code / name lookups by substring or fuzzy match
CREATE INDEX idx_course_search_trgm ON course
    USING GIN (course_code gin_trgm_ops, name_en gin_trgm_ops, name_zh gin_trgm_ops);

-- Prerequisites: "which courses does this one unlock?" (reverse lookup;
-- the primary key already covers lookups by course_id)
CREATE INDEX idx_prereq_reverse ON course_prerequisite(prereq_course_id);

-- Bookmarks / follows: the primary keys cover "my bookmarks / my follows";
-- these cover the other direction (cascading deletes, the feed's course join)
CREATE INDEX idx_bookmark_post ON bookmark(post_id);
CREATE INDEX idx_follow_course ON course_follow(course_id);

-- Hashtags: posts with a given tag (the PK covers "tags of a post")
CREATE INDEX idx_post_hashtag_tag ON post_hashtag(tag_id);

-- Media: a post's or comment's attachments, and a user's pending uploads
CREATE INDEX idx_media_post ON media(post_id, position) WHERE post_id IS NOT NULL;
CREATE INDEX idx_media_comment ON media(comment_id, position) WHERE comment_id IS NOT NULL;
CREATE INDEX idx_media_unattached ON media(uploader_id)
    WHERE post_id IS NULL AND comment_id IS NULL;

-- =============================================================
-- VIEWS
-- =============================================================

-- Course equivalence: the same real course is sometimes listed in two
-- programs under different codes (e.g. BM "Statistics II" is BM_E111 in the
-- Strategy & Marketing track and BM_E201 in Supply Chain). Courses in the
-- same department with the same English name are treated as one course, so
-- completing either satisfies both. Every course is equivalent to itself.
--
-- A view (not a table) because equivalence is fully derived from course and
-- program: nothing to keep in sync when the catalog changes.
CREATE VIEW course_equivalence AS
SELECT c.course_id, e.course_id AS equivalent_course_id
FROM course c
JOIN program p  ON p.program_id = c.program_id
JOIN program ep ON ep.department_id = p.department_id
JOIN course e   ON e.program_id = ep.program_id
               AND lower(e.name_en) = lower(c.name_en);

-- =============================================================
-- SEED DATA: Categories
-- =============================================================
INSERT INTO category (name_en, name_zh, description_en, description_zh, icon)
VALUES
    ('Campus Life',     '校園生活',   'Daily campus happenings, events, and student life',
                                      '校園日常、活動與學生生活', 'campus'),
    ('Hualien Tips',    '花蓮攻略',   'Food, travel, and local recommendations in Hualien',
                                      '花蓮美食、旅遊與在地推薦', 'location'),
    ('Q&A',             '問與答',     'Ask questions and get help from fellow students',
                                      '提問並獲得同學們的幫助', 'help'),
    ('Confessions',     '匿名告白',   'Share thoughts anonymously',
                                      '匿名分享心情', 'heart'),
    ('Academics',       '課業討論',   'Course discussions, study groups, and academic resources',
                                      '課程討論、讀書會與學習資源', 'book'),
    ('Housing',         '租屋資訊',   'Off-campus housing, roommates, and dorm life',
                                      '校外租屋、室友與宿舍生活', 'home');
