# Normalization Analysis — NDHU Student Hub

This document verifies that every table in the schema satisfies **Third Normal Form (3NF)** and **Boyce-Codd Normal Form (BCNF)**.

---

## Definitions

- **1NF**: All attributes are atomic (no repeating groups or multi-valued attributes).
- **2NF**: 1NF + no partial dependencies (every non-key attribute depends on the *entire* primary key, not just part of it).
- **3NF**: 2NF + no transitive dependencies (no non-key attribute depends on another non-key attribute).
- **BCNF**: For every non-trivial functional dependency X → Y, X is a superkey.

---

## Table-by-Table Analysis

### 1. department

| Attribute      | Type         |
|----------------|--------------|
| department_id  | PK           |
| name_en        | non-key      |
| name_zh        | non-key      |
| college_en     | non-key      |
| college_zh     | non-key      |
| student_id_code | UK (nullable) |

**Functional dependencies:**
- department_id → name_en, name_zh, college_en, college_zh, student_id_code
- student_id_code → department_id (candidate key where present)

**Potential concern:** `college_en` and `college_zh` could be seen as dependent on a "college" entity, creating a transitive dependency (`department_id → college → college_en, college_zh`). However, since we don't track colleges as independent entities and a department's college assignment is a stable 1:1 mapping at NDHU, this denormalization is intentional to avoid an unnecessary join. If NDHU had many departments per college and college data changed frequently, we would extract a `college` table.

**Verdict: BCNF** ✓ (with documented intentional denormalization for college)

---

### 2. program

| Attribute        | Type    |
|------------------|---------|
| program_id       | PK      |
| department_id    | FK      |
| name_en          | non-key |
| name_zh          | non-key |
| required_credits | non-key |
| program_type     | non-key |
| offered_from     | non-key |
| offered_until    | non-key |

**Functional dependencies:**
- program_id → department_id, name_en, name_zh, required_credits, program_type, offered_from, offered_until

The offered range describes the program itself (which cohorts' curricula include it), so it depends on program_id alone.

All non-key attributes depend solely on the primary key. No partial or transitive dependencies.

**Verdict: BCNF** ✓

---

### 3. course

| Attribute         | Type    |
|-------------------|---------|
| course_id         | PK      |
| course_code       | UK      |
| program_id        | FK      |
| name_en           | non-key |
| name_zh           | non-key |
| credits           | non-key |
| typical_year      | non-key |
| typical_semester  | non-key |
| required_in_track | non-key |

**Functional dependencies:**
- course_id → all other attributes
- course_code → all other attributes (candidate key)

Both candidate keys are superkeys, so every determinant is a superkey.

**Verdict: BCNF** ✓

---

### 4. user

| Attribute          | Type    |
|--------------------|---------|
| user_id            | PK      |
| email              | UK      |
| username           | UK      |
| password_hash      | non-key |
| display_name       | non-key |
| department_id      | FK      |
| year_of_study      | non-key |
| preferred_language | non-key |
| created_at         | non-key |
| is_active          | non-key |
| is_moderator       | non-key |
| degree_level       | generated |
| entry_year         | generated |

**Functional dependencies:**
- user_id → all other attributes
- email → all other attributes (candidate key)
- username → all other attributes (candidate key)

Three candidate keys, all are superkeys. No non-key attribute determines another non-key attribute.

`degree_level` and `entry_year` are derived from the email (email → degree_level, entry_year). That is not a transitive dependency: the determinant, `email`, is a candidate key. They are `GENERATED ALWAYS … STORED` columns, so the database computes them and they can never contradict the email (no update anomaly). `department_id` is *not* derived: a student may change it (e.g. after transferring), and it is NULL for departments the app doesn't cover, so the ID's department code only provides its initial value.

**Verdict: BCNF** ✓

---

### 5. category

| Attribute      | Type    |
|----------------|---------|
| category_id    | PK      |
| name_en        | non-key |
| name_zh        | non-key |
| description_en | non-key |
| description_zh | non-key |
| icon           | non-key |
| created_by     | FK      |
| created_at     | non-key |

**Functional dependencies:**
- category_id → all other attributes
- lower(name_en) → category_id, lower(name_zh) → category_id (unique expression indexes make the names candidate keys, ignoring case)

Every determinant is a candidate key. created_by records who made the category and depends only on it.

**Verdict: BCNF** ✓

---

### 6. post

| Attribute    | Type    |
|--------------|---------|
| post_id      | PK      |
| user_id      | FK      |
| category_id  | FK      |
| course_id    | FK      |
| title        | non-key |
| body         | non-key |
| is_anonymous | non-key |
| language     | non-key |
| created_at   | non-key |
| updated_at   | non-key |
| is_deleted   | non-key |
| repost_of_id | FK (self) |

**Functional dependencies:**
- post_id → all other attributes

No partial dependencies (single-column PK). No transitive dependencies — `user_id`, `category_id`, `course_id`, and `repost_of_id` are FKs pointing to other rows, not determining non-key attributes within this table. A repost stores only the reference, never a copy of the original's title or body, so editing the original needs no update to its reposts. The partial unique index on (repost_of_id, user_id) applies to live reposts only, so it is a business rule, not a candidate key.

**Verdict: BCNF** ✓

---

### 7. comment

| Attribute          | Type    |
|--------------------|---------|
| comment_id         | PK      |
| post_id            | FK      |
| user_id            | FK      |
| parent_comment_id  | FK      |
| body               | non-key |
| is_anonymous       | non-key |
| created_at         | non-key |
| updated_at         | non-key |
| is_deleted         | non-key |

**Functional dependencies:**
- comment_id → all other attributes

Same structure as post. Self-referencing FK (parent_comment_id) doesn't create a transitive dependency — it references the same table's PK.

**Verdict: BCNF** ✓

---

### 8. content_like

| Attribute   | Type        |
|-------------|-------------|
| user_id     | PK, FK      |
| target_type | PK          |
| target_id   | PK          |
| created_at  | non-key     |

**Functional dependencies:**
- (user_id, target_type, target_id) → created_at

The only determinant is the whole primary key. (It replaced an up/down `vote` table that had a surrogate `vote_id` plus a UNIQUE on the same three columns; a like carries no value, so the natural key is enough.)

**Note on polymorphic pattern:** The (target_type, target_id) pair doesn't have a formal FK constraint because it references different tables depending on target_type. This is a known trade-off — referential integrity for likes is enforced at the application layer. The alternative (separate `post_like` and `comment_like` tables) would be fully normalized but adds complexity for a simple feature.

**Verdict: BCNF** ✓

---

### 9. course_review

| Attribute      | Type    |
|----------------|---------|
| review_id      | PK      |
| course_id      | FK      |
| user_id        | FK      |
| rating         | non-key |
| difficulty     | non-key |
| workload       | non-key |
| body           | non-key |
| is_anonymous   | non-key |
| semester_taken | non-key |
| grade_received | non-key |
| created_at     | non-key |

**Functional dependencies:**
- review_id → all other attributes
- (user_id, course_id) → all other attributes (candidate key via UNIQUE constraint)

Both determinants are superkeys. No transitive dependencies — `semester_taken` and `grade_received` describe *this review*, not the course or user independently.

**Verdict: BCNF** ✓

---

### 10. report

| Attribute   | Type    |
|-------------|---------|
| report_id   | PK      |
| reporter_id | FK      |
| target_type | non-key |
| target_id   | non-key |
| reason      | non-key |
| description | non-key |
| status      | non-key |
| created_at  | non-key |
| resolved_at | non-key |
| resolved_by | FK      |

**Functional dependencies:**
- report_id → all other attributes

Simple single-key table. Same polymorphic note as content_like applies to (target_type, target_id).

`resolved_by` depends on the report (who closed *this* report), not on the target: two reports on the same post may in principle be closed by different moderators, so (target_type, target_id) → resolved_by does not hold and there is no transitive dependency. The CHECK linking `status` and `resolved_at` is a row-level integrity rule, not a functional dependency.

**Verdict: BCNF** ✓

---

### 11. user_enrollment ★ NEW

| Attribute     | Type    |
|---------------|---------|
| enrollment_id | PK      |
| user_id       | FK      |
| program_id    | FK      |
| enrolled_at   | non-key |
| is_active     | non-key |

**Functional dependencies:**
- enrollment_id → all other attributes
- (user_id, program_id) → enrollment_id, enrolled_at, is_active (candidate key via UNIQUE constraint)

Both determinants are superkeys. No transitive dependencies — `enrolled_at` and `is_active` describe the enrollment relationship itself, not derivable from user or program alone.

**Verdict: BCNF** ✓

---

### 12. course_completion ★ NEW

| Attribute      | Type    |
|----------------|---------|
| completion_id  | PK      |
| user_id        | FK      |
| course_id      | FK      |
| semester_taken | non-key |
| grade          | non-key |
| status         | non-key |
| created_at     | non-key |

**Functional dependencies:**
- completion_id → all other attributes
- (user_id, course_id) → completion_id, semester_taken, grade, status, created_at (candidate key via UNIQUE constraint)

Both determinants are superkeys. No transitive dependencies:
- `semester_taken` describes when this specific user took this specific course
- `grade` describes this user's performance in this course
- `status` describes this user's current state with this course

None of these non-key attributes depend on each other — `grade` doesn't determine `status` (a student could have grade 'A' and status 'completed', or grade NULL and status 'in_progress').

**Design note:** We deliberately do NOT store `credits_completed` or `progress_percentage` in this table or in `user_enrollment`. These values are derived from joining `course_completion` with `course` and `program`, computed at query time. Storing them would create update anomalies — adding/removing a course completion would require recalculating and updating the enrollment row.

**Verdict: BCNF** ✓

---

## Summary

| Table             | 1NF | 2NF | 3NF | BCNF | Notes |
|-------------------|-----|-----|-----|------|-------|
| department        | ✓   | ✓   | ✓   | ✓    | college denormalization documented |
| program           | ✓   | ✓   | ✓   | ✓    | |
| course            | ✓   | ✓   | ✓   | ✓    | |
| user              | ✓   | ✓   | ✓   | ✓    | 3 candidate keys |
| category          | ✓   | ✓   | ✓   | ✓    | |
| post              | ✓   | ✓   | ✓   | ✓    | |
| comment           | ✓   | ✓   | ✓   | ✓    | self-referencing FK |
| content_like      | ✓   | ✓   | ✓   | ✓    | polymorphic target |
| course_review     | ✓   | ✓   | ✓   | ✓    | 2 candidate keys |
| report            | ✓   | ✓   | ✓   | ✓    | polymorphic target |
| user_enrollment ★ | ✓   | ✓   | ✓   | ✓    | 2 candidate keys |
| course_completion ★| ✓   | ✓   | ✓   | ✓    | 2 candidate keys, derived fields NOT stored |
| course_prerequisite| ✓   | ✓   | ✓   | ✓    | all-key, acyclic by trigger |
| bookmark          | ✓   | ✓   | ✓   | ✓    | composite key, M:N |
| course_follow     | ✓   | ✓   | ✓   | ✓    | composite key, M:N |
| hashtag           | ✓   | ✓   | ✓   | ✓    | name is a candidate key |
| post_hashtag      | ✓   | ✓   | ✓   | ✓    | all-key, M:N (derived, synced in-transaction) |
| media             | ✓   | ✓   | ✓   | ✓    | 2 candidate keys, kind derived from mime_type |

### 14. bookmark / 15. course_follow

**Attributes:** (user_id, post_id, created_at) and (user_id, course_id, created_at)

**Candidate keys:** (user_id, post_id) and (user_id, course_id) respectively.

**Functional dependencies:** (user_id, post_id) → created_at, and likewise for
follows. The only determinant is the whole key, and `created_at` depends on the
full key (when *this* user saved *this* post), not on either part alone, so there
are no partial dependencies (2NF) or transitive dependencies (3NF).

**Verdict: BCNF** ✓

---

### 16. hashtag / post_hashtag

**hashtag(tag_id, name):** tag_id → name and name → tag_id (UNIQUE); both determinants are keys. **BCNF** ✓

**post_hashtag(post_id, tag_id):** all-key relation, only trivial dependencies. **BCNF** ✓

**Design note — derived data:** a post's tags are determined by its text, so
post_hashtag is redundant with post.body in the inter-relational sense (normal
forms judge each relation alone, and both are in BCNF). The risk of storing it
is drift — editing the text without updating the tags. The API removes that risk
by rewriting a post's tag rows in the same transaction that writes the post. The
alternative, scanning every post body with a regex per query, can't use an index.

---

### 17. media

**Attributes:** media_id, uploader_id, storage_key, mime_type, size_bytes, created_at, post_id, comment_id, position

**Candidate keys:** media_id, storage_key (UNIQUE).

**Functional dependencies:** media_id → all others; storage_key → all others. Both determinants are keys.

**Design note:** whether a file is an image or a video is determined by `mime_type` (`video/*` vs `image/*`). Storing a `kind` column too would create the transitive dependency media_id → mime_type → kind, so it is computed when needed instead. A medium belongs to a post *or* a comment (two nullable FKs with a CHECK that at most one is set) rather than a polymorphic (target_type, target_id) pair, so both references keep real foreign keys and cascade on delete.

**Verdict: BCNF** ✓

---

### Search indexes and normal form

Post search uses a full-text **expression index** on
`setweight(to_tsvector('english', title), 'A') || setweight(to_tsvector('english', body), 'B')`
instead of a stored `search_vector` column. A stored column would be derived
from `title` and `body` (post_id → title, body → search_vector — a transitive
dependency, violating 3NF) and could drift if not kept in sync. The expression
index gives the same query speed while `post` keeps only base attributes. The
trigram indexes (`pg_trgm`) are likewise pure access structures and add no
attributes, so all normal-form verdicts above are unchanged.

---

### 13. course_prerequisite

**Attributes:** course_id, prereq_course_id

**Candidate key:** (course_id, prereq_course_id) — the whole relation.

**Functional dependencies:** only the trivial ones. An all-key relation with no
non-key attributes cannot have partial or transitive dependencies.

**Design note:** acyclicity is a property of the whole relation, not of a row,
so it can't be a CHECK; it is enforced by the `trg_prerequisite_no_cycle`
trigger. Transitive prerequisites are computed with a recursive query instead of
being stored, which would create update anomalies when a prerequisite changes.

**Verdict: BCNF** ✓

---

### View: course_equivalence

`course_equivalence(course_id, equivalent_course_id)` pairs courses with the same English name in the same department. It is a **view**, not a table: the pairs are fully determined by `course.name_en` and `program.department_id`, so storing them would duplicate that information and create an update anomaly (renaming a course would require fixing the pairs by hand). Views add no stored attributes, so they do not affect the normal-form analysis.

**All 18 tables satisfy BCNF.** The only intentional denormalization is the college columns in the department table, which avoids an unnecessary join for a stable 1:1 mapping.
