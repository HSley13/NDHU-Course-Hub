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
// A registered student. Email is their student ID @gms.ndhu.edu.tw;
// DegreeLevel and EntryYear are generated from it by the database.
// PasswordHash is NEVER sent in API responses (no json tag).
type User struct {
	UserID            int       `json:"user_id"`
	Email             string    `json:"email"`
	Username          string    `json:"username"`
	PasswordHash      string    `json:"-"` // "-" means: never serialize to JSON
	DisplayName       string    `json:"display_name"`
	DepartmentID      *string   `json:"department_id"`
	YearOfStudy       *int      `json:"year_of_study"`
	PreferredLanguage string    `json:"preferred_language"`
	CreatedAt         time.Time `json:"created_at"`
	IsActive          bool      `json:"is_active"`
	IsModerator       bool      `json:"is_moderator"`
	DegreeLevel       string    `json:"degree_level"` // "bachelor", "master", "phd"
	EntryYear         int       `json:"entry_year"`   // 民國 year, e.g. 113
}

// Author is the public identity shown next to a post, comment, or review.
// It is nil in API responses when the item is anonymous, so the frontend
// never receives the author's identity for anonymous content.
type Author struct {
	UserID      int    `json:"user_id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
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
	// StudentIDCode is the 系所代碼 in digits 5-6 of its students' IDs
	StudentIDCode *string `json:"student_id_code"`
}

// =====================
// Program — maps to the "program" table
// =====================
// A track within a department — required or elective.
// required_credits of 0 means the track has no fixed credit requirement.
type Program struct {
	ProgramID       string `json:"program_id"`
	DepartmentID    string `json:"department_id"`
	NameEN          string `json:"name_en"`
	NameZH          string `json:"name_zh"`
	RequiredCredits int    `json:"required_credits"`
	ProgramType     string `json:"program_type"` // "required" or "elective_track"
	// Entry years (民國) whose students may choose it; nil = no bound
	OfferedFrom  *int `json:"offered_from"`
	OfferedUntil *int `json:"offered_until"`
}

// =====================
// Course — maps to the "course" table
// =====================
// An individual course within a program. course_id is the surrogate PK
// used by foreign keys; course_code is the human-readable key used in URLs.
// typical_year and typical_semester are nullable for elective courses
// that don't have a fixed slot in the curriculum.
type Course struct {
	CourseID        int    `json:"course_id"`
	CourseCode      string `json:"course_code"`
	ProgramID       string `json:"program_id"`
	NameEN          string `json:"name_en"`
	NameZH          string `json:"name_zh"`
	Credits         int    `json:"credits"`
	TypicalYear     *int   `json:"typical_year"`
	TypicalSemester *int   `json:"typical_semester"`
	RequiredInTrack bool   `json:"required_in_track"`
	// Codes of the same course listed in other programs of the department
	// (from the course_equivalence view); completing either counts for both.
	EquivalentCodes []string `json:"equivalent_codes"`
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
// CourseCode is joined in from the course table for convenience.
type CourseCompletion struct {
	CompletionID  int       `json:"completion_id"`
	UserID        int       `json:"user_id"`
	CourseID      int       `json:"course_id"`
	CourseCode    string    `json:"course_code"`
	SemesterTaken *string   `json:"semester_taken"`
	Grade         *string   `json:"grade"`
	Status        string    `json:"status"` // "completed", "in_progress", "planned"
	CreatedAt     time.Time `json:"created_at"`
}

// =====================
// Category — maps to the "category" table
// =====================
// One of the 6 community board categories (e.g., Campus Life, Confessions).
type Category struct {
	CategoryID    int     `json:"category_id"`
	NameEN        string  `json:"name_en"`
	NameZH        string  `json:"name_zh"`
	DescriptionEN *string `json:"description_en"`
	DescriptionZH *string `json:"description_zh"`
	Icon          *string `json:"icon"`
}

// =====================
// Post — maps to the "post" table
// =====================
// A community board post. is_anonymous controls whether the author's
// identity is revealed in API responses: UserID is never serialized,
// and Author is nil for anonymous posts.
//
// Score, CommentCount, UserVote, and IsMine are computed per request.
type Post struct {
	PostID       int       `json:"post_id"`
	UserID       int       `json:"-"`
	Author       *Author   `json:"author"`
	CategoryID   int       `json:"category_id"`
	CourseID     *int      `json:"course_id"`
	CourseCode   *string   `json:"course_code"` // joined from course, for linking
	Title        string    `json:"title"`
	Body         string    `json:"body"`
	IsAnonymous  bool      `json:"is_anonymous"`
	Language     string    `json:"language"`
	IsDeleted    bool      `json:"-"` // internal flag; deleted posts are filtered out
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Score        int       `json:"score"`
	CommentCount int       `json:"comment_count"`
	UserVote     int       `json:"user_vote"` // -1, 0, or +1 for the current viewer
	IsMine       bool      `json:"is_mine"`
	IsBookmarked bool      `json:"is_bookmarked"` // saved by the current viewer
}

// =====================
// Comment — maps to the "comment" table
// =====================
// Threaded reply on a post. parent_comment_id is a self-referencing FK
// that points back to comment.comment_id for nested replies.
//
// Deleted comments are still returned (with Body blanked) when they have
// replies, so the thread structure is preserved.
type Comment struct {
	CommentID       int       `json:"comment_id"`
	PostID          int       `json:"post_id"`
	UserID          int       `json:"-"`
	Author          *Author   `json:"author"`
	ParentCommentID *int      `json:"parent_comment_id"` // nil = top-level comment
	Body            string    `json:"body"`
	IsAnonymous     bool      `json:"is_anonymous"`
	IsDeleted       bool      `json:"is_deleted"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	Score           int       `json:"score"`
	UserVote        int       `json:"user_vote"`
	IsMine          bool      `json:"is_mine"`
}

// =====================
// CourseReview — maps to the "course_review" table
// =====================
// Structured review with three separate 1-5 ratings.
// UNIQUE(user_id, course_id) — one review per course per student.
type CourseReview struct {
	ReviewID      int       `json:"review_id"`
	CourseID      int       `json:"course_id"`
	CourseCode    string    `json:"course_code"`
	UserID        int       `json:"-"`
	Author        *Author   `json:"author"`
	Rating        int       `json:"rating"`
	Difficulty    int       `json:"difficulty"`
	Workload      int       `json:"workload"`
	Body          *string   `json:"body"`
	IsAnonymous   bool      `json:"is_anonymous"`
	SemesterTaken *string   `json:"semester_taken"`
	GradeReceived *string   `json:"grade_received"`
	CreatedAt     time.Time `json:"created_at"`
	IsMine        bool      `json:"is_mine"`
}

// PrerequisiteCourse is a course in another course's prerequisite chain.
// Depth 1 means a direct prerequisite; Met is nil for logged-out viewers.
type PrerequisiteCourse struct {
	Course
	Depth int   `json:"depth"`
	Met   *bool `json:"met"`
}

// ReviewSummary aggregates all reviews of one course (computed, never stored).
type ReviewSummary struct {
	ReviewCount   int      `json:"review_count"`
	AvgRating     *float64 `json:"avg_rating"` // nil when there are no reviews
	AvgDifficulty *float64 `json:"avg_difficulty"`
	AvgWorkload   *float64 `json:"avg_workload"`
}

// =====================
// Vote — maps to the "vote" table
// =====================
// Polymorphic upvote/downvote. target_type is 'post' or 'comment',
// and target_id references the respective table's PK.
// UNIQUE(user_id, target_type, target_id) — one vote per target per user.
type Vote struct {
	VoteID     int       `json:"vote_id"`
	UserID     int       `json:"user_id"`
	TargetType string    `json:"target_type"` // "post" or "comment"
	TargetID   int       `json:"target_id"`
	Value      int       `json:"value"` // vote_value column: +1 (upvote) or -1 (downvote)
	CreatedAt  time.Time `json:"created_at"`
}

// =====================
// Report — maps to the "report" table
// =====================
// Moderation report against a post, comment, or review. Uses the same
// polymorphic pattern as Vote (target_type + target_id).
type Report struct {
	ReportID    int        `json:"report_id"`
	ReporterID  int        `json:"reporter_id"`
	TargetType  string     `json:"target_type"`
	TargetID    int        `json:"target_id"`
	Reason      string     `json:"reason"` // "spam", "harassment", etc.
	Description *string    `json:"description"`
	Status      string     `json:"status"` // "pending", "reviewed", "resolved", "dismissed"
	CreatedAt   time.Time  `json:"created_at"`
	ResolvedAt  *time.Time `json:"resolved_at"`
}

// =====================
// API-specific structs (not direct table mappings)
// =====================

// ProgramProgress is computed at query time, never stored.
// It aggregates CourseCompletion records for a given enrollment.
//
// TargetCredits is the program's required_credits when set, otherwise the
// sum of all course credits in the program; ProgressPercent is measured
// against it and capped at 100.
type ProgramProgress struct {
	EnrollmentID      int     `json:"enrollment_id"`
	ProgramID         string  `json:"program_id"`
	ProgramNameEN     string  `json:"program_name_en"`
	ProgramNameZH     string  `json:"program_name_zh"`
	TotalCourses      int     `json:"total_courses"`
	CompletedCourses  int     `json:"completed_courses"`
	InProgressCourses int     `json:"in_progress_courses"`
	PlannedCourses    int     `json:"planned_courses"`
	TotalCredits      int     `json:"total_credits"`
	EarnedCredits     int     `json:"earned_credits"`
	TargetCredits     int     `json:"target_credits"`
	RemainingCredits  int     `json:"remaining_credits"`
	ProgressPercent   float64 `json:"progress_percent"` // 0.0 to 100.0
}

// RegisterRequest is the JSON body for POST /auth/register
type RegisterRequest struct {
	Email        string  `json:"email"`
	Username     string  `json:"username"`
	Password     string  `json:"password"`
	DisplayName  string  `json:"display_name"`
	DepartmentID *string `json:"department_id"`
	YearOfStudy  *int    `json:"year_of_study"`
}

// LoginRequest is the JSON body for POST /auth/login
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
