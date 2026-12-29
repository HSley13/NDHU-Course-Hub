# API Reference

REST API of NDHU Student Hub. All routes live under `/api/v1`; authenticated routes read the
session from an `HttpOnly` cookie set by `/auth/login`. Behind Docker the API is reached through
nginx at `http://localhost:5173/api/v1`; in development at `http://localhost:8080/api/v1`.


## Authentication

| Method | Endpoint           | Description              | Auth |
|--------|--------------------|--------------------------|------|
| POST   | `/auth/register`   | Create account           | No   |
| POST   | `/auth/login`      | Login, receive JWT       | No   |
| POST   | `/auth/logout`     | Clear JWT cookie         | Yes  |
| GET    | `/auth/me`         | Get current user profile | Yes  |

## Users

| Method | Endpoint                | Description                  | Auth |
|--------|-------------------------|------------------------------|------|
| PUT    | `/users/me`             | Update profile               | Yes  |
| PUT    | `/users/me/language`    | Switch language preference    | Yes  |
| DELETE | `/users/me`             | Deactivate account           | Yes  |

## Departments & Programs

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| GET    | `/departments`                     | List all departments           | No   |
| GET    | `/departments/:id`                 | Get department details         | No   |
| GET    | `/departments/:id/programs`        | List programs in a department  | No   |
| GET    | `/programs/:id`                    | Get program with its courses   | No   |
| GET    | `/programs/:id/courses`            | List courses in a program      | No   |

## Courses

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

## Academic Progress (Enrollment & Completion)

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

## Community Board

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

## Comments

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| POST   | `/posts/:id/comments`              | Add comment to post            | Yes  |
| PUT    | `/comments/:id`                    | Edit own comment               | Yes  |
| DELETE | `/comments/:id`                    | Soft-delete own comment        | Yes  |

## Course Reviews

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| GET    | `/courses/:code/reviews`           | List reviews for a course      | No   |
| POST   | `/courses/:code/reviews`           | Write a review                 | Yes  |
| PUT    | `/reviews/:id`                     | Edit own review                | Yes  |
| DELETE | `/reviews/:id`                     | Delete own review              | Yes  |

## Photos & Videos

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| POST   | `/uploads`                         | Upload one file (multipart field `file`) → `{media_id, url, kind}` | Yes |
| DELETE | `/uploads/:id`                     | Remove one of my uploads that isn't posted yet | Yes |
| GET    | `/media/:key`                      | The file (supports `Range`, so videos can seek) | No* |

Publish with `media_ids` on `POST /posts` (≤ 10) or `POST /posts/:id/comments` (≤ 4); with media,
the text is optional. Posts and comments carry a `media` array. *Unposted uploads are visible only
to their uploader, and media of deleted posts or comments are not served. A student can have at most
20 unposted uploads.

## Likes

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| PUT    | `/likes/:type/:id`                 | Like a post or comment (`type` = `post` \| `comment`) | Yes |
| DELETE | `/likes/:type/:id`                 | Unlike                         | Yes  |

Both return `{liked, like_count}`. Liking is idempotent: **201** the first time, **200** after that.
Posts and comments carry `like_count` and `liked` (for the current viewer).

## Saved Posts & Followed Courses

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| GET    | `/bookmarks`                       | My saved posts (newest first)  | Yes  |
| PUT    | `/bookmarks/:postId`               | Save a post (idempotent)       | Yes  |
| DELETE | `/bookmarks/:postId`               | Un-save a post                 | Yes  |
| GET    | `/follows`                         | Courses I follow               | Yes  |
| PUT    | `/courses/:code/follow`            | Follow a course (idempotent)   | Yes  |
| DELETE | `/courses/:code/follow`            | Unfollow a course              | Yes  |
| GET    | `/feed?limit=30`                   | New posts & reviews on followed courses | Yes |

## Reports

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| POST   | `/reports`                         | Report a post, comment, or review | Yes |
| GET    | `/reports`                         | List my own reports            | Yes  |

## Moderation (moderators only — others get 403)

| Method | Endpoint                           | Description                    | Auth |
|--------|------------------------------------|--------------------------------|------|
| GET    | `/moderation/reports`              | Pending reports grouped by target, most-reported first | Moderator |
| DELETE | `/categories/:id?move_to=:id`     | Delete a category, moving its posts first | Moderator |
| POST   | `/moderation/decisions`            | `{target_type, target_id, action: "remove" \| "dismiss"}` — closes every pending report on that target | Moderator |

There is no way to become a moderator from the app. Grant it in SQL:

```sql
UPDATE "user" SET is_moderator = TRUE WHERE username = 'your_username';
```

## Response conventions

- Errors are always `{"error": "message"}` with a meaningful status
  (400 validation, 401 auth, 403 not a moderator, 404 missing/not yours, 409 duplicate).
- Lists return `[]`, never `null`. `GET /posts` returns
  `{"posts": [...], "page", "limit", "has_more"}`; `GET /courses/:code/reviews`
  returns `{"summary": {review_count, avg_rating, ...}, "reviews": [...]}`.
- Progress is measured against the program's `required_credits`; programs with
  no fixed requirement (seeded as 0) use the sum of their course credits.
