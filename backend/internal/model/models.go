// Package model defines Go structs that map 1:1 to the PostgreSQL tables.
// These are used for scanning query results and serializing JSON responses.
//
// Each struct's json tags control what the REST API returns.
// Fields like PasswordHash are deliberately excluded from JSON output.
package model

import "time"

// =====================
// User — maps to the "user" table
// =====================
// A registered student. Email must end with @gms.ndhu.edu.tw.
// PasswordHash is NEVER sent in API responses (no json tag).
type User struct {
	UserID            int       `json:"user_id"`
	Email             string    `json:"email"`
	Username          string    `json:"username"`
	PasswordHash      string    `json:"-"` // "-" means: never serialize to JSON
	DisplayName       *string   `json:"display_name"`
	DepartmentID      *string   `json:"department_id"`
	YearOfStudy       *int      `json:"year_of_study"`
	PreferredLanguage string    `json:"preferred_language"`
	CreatedAt         time.Time `json:"created_at"`
	IsActive          bool      `json:"is_active"`
}

// =====================
// Department — maps to the "department" table
// =====================
// One of the 3 departments: CSIE, FIN, BM.
// college_en/zh is intentional denormalization (all depts in a college share the value).
type Department struct {
	DepartmentID string `json:"department_id"`
	NameEN       string `json:"name_en"`
	NameZH       string `json:"name_zh"`
	CollegeEN    string `json:"college_en"`
	CollegeZH    string `json:"college_zh"`
}

// =====================
// Program — maps to the "program" table
// =====================
// A track within a department — required or elective.
// required_credits is nullable because some tracks don't have a fixed number.
type Program struct {
	ProgramID       string `json:"program_id"`
	DepartmentID    string `json:"department_id"`
	NameEN          string `json:"name_en"`
	NameZH          string `json:"name_zh"`
	RequiredCredits *int   `json:"required_credits"`
	ProgramType     string `json:"program_type"` // "required" or "elective_track"
}

// =====================
// Course — maps to the "course" table
// =====================
// An individual course within a program.
// typical_year and typical_semester are nullable for elective courses
// that don't have a fixed slot in the curriculum.
type Course struct {
	CourseCode      string `json:"course_code"`
	ProgramID       string `json:"program_id"`
	NameEN          string `json:"name_en"`
	NameZH          string `json:"name_zh"`
	Credits         int    `json:"credits"`
	TypicalYear     *int   `json:"typical_year"`
	TypicalSemester *int   `json:"typical_semester"`
	RequiredInTrack bool   `json:"required_in_track"`
}

// =====================
// UserEnrollment — maps to the "user_enrollment" table
// =====================
// Tracks which programs a student is enrolled in.
// UNIQUE(user_id, program_id) — one enrollment per program per student.
type UserEnrollment struct {
	EnrollmentID int       `json:"enrollment_id"`
	UserID       int       `json:"user_id"`
	ProgramID    string    `json:"program_id"`
	EnrolledAt   time.Time `json:"enrolled_at"`
	IsActive     bool      `json:"is_active"`
}

// =====================
// CourseCompletion — maps to the "course_completion" table
// =====================
// Tracks a student's status for each course: completed, in_progress, or planned.
// UNIQUE(user_id, course_id) — one record per course per student.
type CourseCompletion struct {
	CompletionID  int       `json:"completion_id"`
	UserID        int       `json:"user_id"`
	CourseCode    string    `json:"course_code"`
	SemesterTaken *string   `json:"semester_taken"`
	Grade         *string   `json:"grade"`
	Status        string    `json:"status"` // "completed", "in_progress", "planned"
	CreatedAt     time.Time `json:"created_at"`
}

// =====================
// Category — maps to the "category" table
// =====================
// One of the 8 community board categories (e.g., Campus Life, Confessions).
type Category struct {
	CategoryID  int    `json:"category_id"`
	NameEN      string `json:"name_en"`
	NameZH      string `json:"name_zh"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
}

// =====================
// Post — maps to the "post" table
// =====================
// A community board post. is_anonymous controls whether the author's
// identity is revealed in API responses.
type Post struct {
	PostID      int       `json:"post_id"`
	UserID      int       `json:"user_id"`
	CategoryID  int       `json:"category_id"`
	Title       string    `json:"title"`
	Body        string    `json:"body"`
	IsAnonymous bool      `json:"is_anonymous"`
	IsDeleted   bool      `json:"-"` // internal flag; deleted posts are filtered out
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// =====================
// Comment — maps to the "comment" table
// =====================
// Threaded reply on a post. parent_comment_id is a self-referencing FK
// that points back to comment.comment_id for nested replies.
type Comment struct {
	CommentID       int       `json:"comment_id"`
	PostID          int       `json:"post_id"`
	UserID          int       `json:"user_id"`
	ParentCommentID *int      `json:"parent_comment_id"` // nil = top-level comment
	Body            string    `json:"body"`
	IsAnonymous     bool      `json:"is_anonymous"`
	IsDeleted       bool      `json:"-"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// =====================
// CourseReview — maps to the "course_review" table
// =====================
// Structured review with three separate 1-5 ratings.
// UNIQUE(course_code, user_id) — one review per course per student.
type CourseReview struct {
	ReviewID         int       `json:"review_id"`
	CourseCode       string    `json:"course_code"`
	UserID           int       `json:"user_id"`
	RatingOverall    int       `json:"rating_overall"`
	RatingDifficulty int       `json:"rating_difficulty"`
	RatingWorkload   int       `json:"rating_workload"`
	ReviewText       *string   `json:"review_text"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// =====================
// Vote — maps to the "vote" table
// =====================
// Polymorphic upvote/downvote. target_type is 'post' or 'comment',
// and target_id references the respective table's PK.
// UNIQUE(user_id, target_type, target_id) — one vote per target per user.
type Vote struct {
	VoteID     int    `json:"vote_id"`
	UserID     int    `json:"user_id"`
	TargetType string `json:"target_type"` // "post" or "comment"
	TargetID   int    `json:"target_id"`
	Value      int    `json:"value"` // +1 (upvote) or -1 (downvote)
}

// =====================
// Report — maps to the "report" table
// =====================
// Moderation report against a post or comment. Uses the same polymorphic
// pattern as Vote (target_type + target_id).
type Report struct {
	ReportID   int       `json:"report_id"`
	UserID     int       `json:"user_id"`
	TargetType string    `json:"target_type"`
	TargetID   int       `json:"target_id"`
	Reason     string    `json:"reason"` // "spam", "harassment", etc.
	Details    *string   `json:"details"`
	Status     string    `json:"status"` // "pending", "reviewed", "dismissed"
	CreatedAt  time.Time `json:"created_at"`
}

// =====================
// API-specific structs (not direct table mappings)
// =====================

// ProgramProgress is computed at query time, never stored.
// It aggregates CourseCompletion records for a given enrollment.
type ProgramProgress struct {
	ProgramID        string  `json:"program_id"`
	ProgramNameEN    string  `json:"program_name_en"`
	ProgramNameZH    string  `json:"program_name_zh"`
	TotalCourses     int     `json:"total_courses"`
	CompletedCourses int     `json:"completed_courses"`
	TotalCredits     int     `json:"total_credits"`
	EarnedCredits    int     `json:"earned_credits"`
	ProgressPercent  float64 `json:"progress_percent"` // 0.0 to 100.0
}

// RegisterRequest is the JSON body for POST /auth/register
type RegisterRequest struct {
	Email       string `json:"email"`
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
}

// LoginRequest is the JSON body for POST /auth/login
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
