# NDHU Student Hub — ER Design

## Entities and Attributes

### 1. User
- **user_id** (PK, SERIAL)
- email (UNIQUE, NOT NULL) — the student ID: `學號@gms.ndhu.edu.tw`, 9 characters before the @
- username (UNIQUE, NOT NULL)
- password_hash (NOT NULL)
- display_name (VARCHAR)
- department_id (FK → Department) — nullable, optional profile info
- year_of_study (INT) — 1-6
- preferred_language (ENUM: 'en', 'zh') — default 'en'
- created_at (TIMESTAMP)
- is_active (BOOLEAN, default TRUE)
- is_moderator (BOOLEAN, default FALSE) — may review reports and remove content
- degree_level (ENUM 'bachelor', 'master', 'phd') — GENERATED from the ID's first digit (4 / 6 / 8)
- entry_year (INT) — GENERATED from ID digits 2-4, the 民國 entry year (e.g. 113)

### 2. Department
- **department_id** (PK, VARCHAR) — e.g., 'CSIE', 'FIN', 'BM'
- name_en (VARCHAR, NOT NULL)
- name_zh (VARCHAR, NOT NULL)
- college_en (VARCHAR)
- college_zh (VARCHAR)
- student_id_code (CHAR(2), UNIQUE, nullable) — 系所代碼 in digits 5-6 of student IDs (CSIE 21, BM 32, FIN 36)

### 3. Program
- **program_id** (PK, VARCHAR) — e.g., 'CSIE_FUND', 'FIN_CORE'
- department_id (FK → Department, NOT NULL)
- name_en (VARCHAR, NOT NULL)
- name_zh (VARCHAR, NOT NULL)
- required_credits (INT) — nullable if varies
- program_type (ENUM: 'required', 'elective_track')
- offered_from, offered_until (INT, nullable) — entry years (民國) whose students may choose it; CHECK offered_from <= offered_until

### 4. Course
- **course_id** (PK, SERIAL)
- course_code (VARCHAR, UNIQUE) — e.g., 'CSIE_101'
- program_id (FK → Program, NOT NULL)
- name_en (VARCHAR, NOT NULL)
- name_zh (VARCHAR, NOT NULL)
- credits (INT, NOT NULL)
- typical_year (INT) — nullable (1-4)
- typical_semester (INT) — nullable (1-2)
- required_in_track (BOOLEAN, default FALSE) — for elective track courses

### 5. Category
- **category_id** (PK, SERIAL)
- name_en (VARCHAR, NOT NULL) — e.g., 'Campus Life', 'Hualien Tips'
- name_zh (VARCHAR, NOT NULL) — e.g., '校園生活', '花蓮小撇步'
- description_en (TEXT)
- description_zh (TEXT)
- icon (VARCHAR) — optional emoji or icon class
- created_by (FK → User, nullable) — NULL for built-in categories
- created_at (TIMESTAMP)
- lower(name_en) and lower(name_zh) are each UNIQUE

### 6. Post
- **post_id** (PK, SERIAL)
- user_id (FK → User, NOT NULL)
- category_id (FK → Category, NOT NULL)
- course_id (FK → Course) — nullable, only for course-related posts
- title (VARCHAR, NOT NULL)
- body (TEXT, NOT NULL)
- is_anonymous (BOOLEAN, default FALSE)
- language (ENUM: 'en', 'zh') — language the post was written in
- created_at (TIMESTAMP)
- updated_at (TIMESTAMP)
- is_deleted (BOOLEAN, default FALSE) — soft delete
- repost_of_id (FK → Post, nullable) — the original post when this is a repost; body is the optional comment
- CHECK: a post isn't a repost of itself; only reposts may have an empty title
- One live repost per user per original (partial UNIQUE index on (repost_of_id, user_id) WHERE live)

### 7. Comment
- **comment_id** (PK, SERIAL)
- post_id (FK → Post, NOT NULL)
- user_id (FK → User, NOT NULL)
- parent_comment_id (FK → Comment) — nullable, for threaded replies
- body (TEXT, NOT NULL)
- is_anonymous (BOOLEAN, default FALSE)
- created_at (TIMESTAMP)
- updated_at (TIMESTAMP)
- is_deleted (BOOLEAN, default FALSE)

### 8. ContentLike
- **user_id** (PK part, FK → User)
- **target_type** (PK part, ENUM: 'post', 'comment')
- **target_id** (PK part, INT) — post_id or comment_id
- created_at (TIMESTAMP)
- PRIMARY KEY(user_id, target_type, target_id) — one like per user per target
- Replaced the earlier up/down `vote` table: the board is Instagram-style, so a post's popularity is its like count

### 9. CourseReview
- **review_id** (PK, SERIAL)
- course_id (FK → Course, NOT NULL)
- user_id (FK → User, NOT NULL)
- rating (SMALLINT, CHECK: 1-5) — overall rating
- difficulty (SMALLINT, CHECK: 1-5) — difficulty rating
- workload (SMALLINT, CHECK: 1-5) — workload rating
- body (TEXT) — written review
- is_anonymous (BOOLEAN, default FALSE)
- semester_taken (VARCHAR) — e.g., '113-1' (academic year - semester)
- grade_received (VARCHAR) — optional, e.g., 'A+', 'B'
- created_at (TIMESTAMP)
- UNIQUE(user_id, course_id) — one review per user per course

### 10. Report
- **report_id** (PK, SERIAL)
- reporter_id (FK → User, NOT NULL)
- target_type (ENUM: 'post', 'comment', 'review')
- target_id (INT, NOT NULL)
- reason (ENUM: 'spam', 'harassment', 'inappropriate', 'misinformation', 'other')
- description (TEXT) — optional additional details
- status (ENUM: 'pending', 'reviewed', 'resolved', 'dismissed') — default 'pending'
- created_at (TIMESTAMP)
- resolved_at (TIMESTAMP) — set exactly when status is 'resolved' or 'dismissed' (CHECK)
- resolved_by (FK → User, nullable) — the moderator who closed it

### 11. UserEnrollment ★ NEW — Academic Progress Tracking
- **enrollment_id** (PK, SERIAL)
- user_id (FK → User, NOT NULL)
- program_id (FK → Program, NOT NULL)
- enrolled_at (TIMESTAMP, default CURRENT_TIMESTAMP)
- is_active (BOOLEAN, default TRUE) — user can deactivate tracking
- UNIQUE(user_id, program_id) — one enrollment per user per program

**Why this entity exists:**
A user selects the program(s) they are following (e.g., CSIE Fundamental + Multimedia track).
This lets the system calculate total required credits, completed credits, and remaining courses.
A user can enroll in multiple programs (required core + one or more elective tracks).

### 12. CourseCompletion ★ NEW — Academic Progress Tracking
- **completion_id** (PK, SERIAL)
- user_id (FK → User, NOT NULL)
- course_id (FK → Course, NOT NULL)
- semester_taken (VARCHAR) — e.g., '113-1'
- grade (VARCHAR(5)) — optional, e.g., 'A+', 'B-'
- status (ENUM: 'completed', 'in_progress', 'planned') — default 'completed'
- created_at (TIMESTAMP, default CURRENT_TIMESTAMP)
- UNIQUE(user_id, course_id) — one completion record per user per course

**Why this entity exists:**
Tracks which courses a student has completed, is currently taking, or plans to take.
Combined with UserEnrollment, the system can compute:
- Credits completed vs. required for each enrolled program
- Percentage progress through the program
- Which courses are still remaining
- A visual progress dashboard

### 13. CoursePrerequisite — Course Planning
- **course_id** (PK, FK → Course) — the course that has a requirement
- **prereq_course_id** (PK, FK → Course) — the course that must be completed first
- CHECK(course_id <> prereq_course_id); cycles rejected by a trigger

**Why this entity exists:**
Course → Course is a many-to-many self-relationship (a course can need several
courses and unlock several), so it needs its own table. Recursive queries over
it give a course's full prerequisite chain and the courses a student can take next.
The seeded relationships are curated from the course sequence (I → II courses and
Programming → Data Structures → Algorithms), not an official NDHU list.


### 14. Bookmark — Saved Posts
- **user_id** (PK, FK → User)
- **post_id** (PK, FK → Post)
- created_at (TIMESTAMP, default CURRENT_TIMESTAMP)

**Why this entity exists:** User ↔ Post "saves" is many-to-many, with the save
time as a relationship attribute (used to order the saved list).

### 15. CourseFollow — Followed Courses
- **user_id** (PK, FK → User)
- **course_id** (PK, FK → Course)
- created_at (TIMESTAMP, default CURRENT_TIMESTAMP)

**Why this entity exists:** User ↔ Course "follows" is many-to-many; a student's
feed shows new posts and reviews for the courses they follow.

### 16. Hashtag / PostHashtag
- Hashtag: **tag_id** (PK, SERIAL), name (VARCHAR(50), UNIQUE, stored lowercase)
- PostHashtag: **post_id** (PK, FK → Post), **tag_id** (PK, FK → Hashtag)

**Why these exist:** Post ↔ Hashtag is many-to-many. The tags come from `#words`
in the post text; storing the pairs makes "posts tagged #x" and "trending tags"
index lookups. The API rewrites a post's tags in the same transaction as the post.

### 17. Media — Photos and Videos
- **media_id** (PK, SERIAL)
- uploader_id (FK → User, NOT NULL)
- storage_key (VARCHAR, UNIQUE) — random file name in object storage
- mime_type (CHECK: jpeg/png/gif/webp images, mp4/webm videos) — image vs video follows from it
- size_bytes (INT, > 0)
- created_at (TIMESTAMP)
- post_id (FK → Post, nullable), comment_id (FK → Comment, nullable) — CHECK at most one is set; both NULL = uploaded, not yet attached
- position (SMALLINT) — order within the post or comment


## Relationships

1. User → Department: Many-to-One (optional)
   - A user MAY belong to one department
   - A department has many users

2. Department → Program: One-to-Many
   - Each department has multiple programs
   - Each program belongs to exactly one department

3. Program → Course: One-to-Many
   - Each program contains multiple courses
   - Each course belongs to exactly one program

4. User → Post: One-to-Many
   - A user can create many posts
   - Each post is created by exactly one user

5. Category → Post: One-to-Many
   - Each category contains many posts
   - Each post belongs to exactly one category

6. Course → Post: One-to-Many (optional)
   - A course can have many discussion posts
   - A post MAY be linked to a course

7. Post → Comment: One-to-Many
   - Each post can have many comments
   - Each comment belongs to exactly one post

8. Comment → Comment: Self-referencing (parent-child)
   - A comment may be a reply to another comment
   - Enables threaded discussions

9. User → Comment: One-to-Many
   - A user can write many comments

10. User → ContentLike: One-to-Many
    - A user can like many posts and comments (once each)
    - Composite unique constraint: (user_id, target_type, target_id)

11. User → CourseReview: One-to-Many
    - A user can write many reviews (one per course)
    - Composite unique constraint: (user_id, course_id)

12. Course → CourseReview: One-to-Many
    - A course can have many reviews

13a. User → Category (created_by): One-to-Many (optional)
    - A student can create categories; built-in ones have no creator

13. User → Report: One-to-Many
    - A user can file many reports
    - A second User → Report relationship (resolved_by): a moderator closes many reports

14. ★ User → UserEnrollment: One-to-Many
    - A user can enroll in multiple programs
    - Each enrollment belongs to exactly one user

15. ★ Program → UserEnrollment: One-to-Many
    - A program can have many enrolled users
    - Each enrollment references exactly one program

16. ★ User → CourseCompletion: One-to-Many
    - A user can mark many courses as completed/in-progress/planned
    - Each completion record belongs to exactly one user

17. ★ Course → CourseCompletion: One-to-Many
    - A course can appear in many users' completion records
    - Each completion record references exactly one course

18. Course → Course (prerequisite): Many-to-Many (self), via CoursePrerequisite
    - A course may require several courses and unlock several
    - The prerequisite graph must be acyclic

19. User → Post (bookmark): Many-to-Many, via Bookmark
    - A user can save many posts; a post can be saved by many users

20. User → Course (follow): Many-to-Many, via CourseFollow
    - A user can follow many courses; a course can have many followers


## Cardinality Summary

| Relationship                | Cardinality |
|-----------------------------|-------------|
| User ↔ Department           | N:1         |
| Department ↔ Program        | 1:N         |
| Program ↔ Course            | 1:N         |
| User ↔ Post                 | 1:N         |
| Category ↔ Post             | 1:N         |
| Course ↔ Post               | 1:N (opt)   |
| Post ↔ Comment              | 1:N         |
| Comment ↔ Comment           | 1:N (self)  |
| User ↔ Comment              | 1:N         |
| User ↔ ContentLike          | 1:N         |
| User ↔ CourseReview          | 1:N         |
| Course ↔ CourseReview        | 1:N         |
| User ↔ Report               | 1:N         |
| User ↔ Report (resolved_by) | 1:N (opt)   |
| User ↔ UserEnrollment ★     | 1:N         |
| Program ↔ UserEnrollment ★  | 1:N         |
| User ↔ CourseCompletion ★   | 1:N         |
| Course ↔ CourseCompletion ★ | 1:N         |
| Course ↔ Course (prereq)    | M:N (self)  |
| User ↔ Post (bookmark)      | M:N         |
| User ↔ Course (follow)      | M:N         |
| Post ↔ Hashtag              | M:N         |
| Post ↔ Post (repost)        | 1:N (self, opt) |
| User ↔ Media (uploader)     | 1:N         |
| Post ↔ Media                | 1:N (opt)   |
| Comment ↔ Media             | 1:N (opt)   |


## Business Rules / Constraints

1. **Student-only registration**: email MUST be a student ID address, `^[468][0-9]{3}[0-9a-z]{2}[0-9]{3}@gms.ndhu.edu.tw$` (degree digit, 3-digit entry year, 2-character department code, class digit, 2-digit serial). Staff addresses use names, so they are rejected. Registration fills department_id from the department code when it is one of ours.
2. **One like per target**: PRIMARY KEY(user_id, target_type, target_id); liking again is a no-op
3. **One review per course per user**: UNIQUE(user_id, course_id)
4. **Anonymity is per-item**: each post, comment, and review has its own is_anonymous flag
5. **Soft deletes**: posts and comments use is_deleted flag (preserve data integrity for likes/reports)
6. **Cascading**: deleting a post should cascade to its comments, likes, and reports
7. **Language field on posts**: indicates the language the content was written in (not a translation)
8. **UI language preference**: stored on User, determines interface language (labels, buttons, navigation)
9. ★ **One enrollment per program per user**: UNIQUE(user_id, program_id)
9a. **One elective track per department, from your cohort's curriculum**: a student follows the department's required programs plus at most one elective track, which must be offered to their entry year (CSIE ≤113: Multimedia & Intelligent Computing or Network & System; ≥114: Information Technology & Intelligent Systems). It spans several tables, so a trigger (`check_track_enrollment`) enforces it, locking the student's row so concurrent requests can't pick two tracks. The track can be chosen later — first- and second-year students usually follow only the required programs.
10. ★ **One completion record per course per user**: UNIQUE(user_id, course_id)
11. ★ **Completion status enum**: must be 'completed', 'in_progress', or 'planned'
12. ★ **Progress calculation**: credits_completed / required_credits computed at query time, not stored (avoids stale data)
13. **Course equivalence**: courses in the same department with the same English name (e.g. BM_E111 / BM_E201 "Statistics II") are the same real course listed in two programs; completing either one counts for both. Derived by the `course_equivalence` view, never stored.
14. **Acyclic prerequisites**: no course may (directly or transitively) require itself — CHECK for the direct case, a trigger with a recursive query for longer cycles. A prerequisite counts as met when the student completed it or an equivalent course.
20. **Media**: images (JPEG/PNG/GIF/WebP, ≤ 10 MB) and videos (MP4/WebM, ≤ 50 MB); the type is detected from the file's content, not its name. Up to 10 per post and 4 per comment; only the uploader can attach an upload, and only once. Media of a deleted post or comment are no longer served.
19. **Reposts**: reposting a repost reposts the original, so repost_of_id never chains. A student has at most one live repost of a post; deleting it is "un-reposting".
18. **Hashtags**: `#word` in a post's title or body (letters/digits/underscore, any script, at least one letter, ≤ 50 characters, ≤ 30 per post; not inside code). Case-insensitive: stored lowercase.
15. **One bookmark / follow per pair**: PRIMARY KEY(user_id, post_id) and (user_id, course_id); saving or following twice is a no-op. Deleted (soft-deleted) posts are hidden from saved lists.
17. **Student-created categories**: any logged-in student can create a category (names unique ignoring case, at most 3 per student per day). Moderators can delete any category; one that still has posts must name another category to move them to, done in one transaction.
16. **Moderation**: only users with is_moderator see the report queue. A decision closes every pending report on the same target at once: "remove" soft-deletes the post/comment (reviews have no soft delete, so they are deleted) and marks the reports 'resolved'; "dismiss" leaves the content and marks them 'dismissed'. Moderators see the real author even of anonymous content — the reason user_id is stored on anonymous items.
