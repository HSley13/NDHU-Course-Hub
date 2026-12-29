// Auth handlers — registration, login, logout, and "who am I".
//
// Registration flow:
//  1. Validate the email is a student-ID address (學號@gms.ndhu.edu.tw)
//  2. Hash password with bcrypt
//  3. INSERT into users table
//  4. Return the created user (without password hash)
//
// Login flow:
//  1. Look up user by email
//  2. Compare password against bcrypt hash
//  3. Generate JWT
//  4. Set JWT in HTTP-only cookie
package handler

import (
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// studentEmail matches a student's school address: the 9-character student
// ID (degree 4/6/8, 3-digit entry year, 2-character department code,
// class digit, 2-digit serial) @gms.ndhu.edu.tw. Mirrors the CHECK on
// "user".email; staff addresses (names) don't match.
var studentEmail = regexp.MustCompile(`^[468][0-9]{3}[0-9a-z]{2}[0-9]{3}@gms\.ndhu\.edu\.tw$`)

// yearOfStudy returns the student's current year (1 = freshman) for a
// 民國 entry year, or nil when it falls outside 1-6. The academic year
// starts in August.
func yearOfStudy(entryYear int, now time.Time) *int {
	academicYear := now.Year() - 1911
	if now.Month() < time.August {
		academicYear--
	}
	y := academicYear - entryYear + 1
	if y < 1 || y > 6 {
		return nil
	}
	return &y
}

// AuthHandler holds dependencies for auth-related endpoints.
type AuthHandler struct {
	DB        *pgxpool.Pool
	JWTSecret string
	JWTExpiry time.Duration
}

// Register creates a new student account.
// POST /api/v1/auth/register
//
// Validates:
//   - Email must be a student-ID address (students only, not staff)
//
// department_id and year_of_study default to what the student ID says.
//   - Username, email, and password are all required
//   - Email and username must be unique
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	// Validation: all fields required
	if req.Email == "" || req.Username == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "email, username, and password are required")
		return
	}

	// Validation: students only — the address must be a student ID
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !studentEmail.MatchString(email) {
		respondError(w, http.StatusBadRequest,
			"email must be your student ID address, e.g. 411321001@gms.ndhu.edu.tw")
		return
	}

	// Validation: password strength. bcrypt only uses the first 72 bytes,
	// so longer passwords would be silently truncated — reject them instead.
	if len(req.Password) < 8 || len(req.Password) > 72 {
		respondError(w, http.StatusBadRequest, "password must be 8 to 72 characters")
		return
	}

	if len(req.Username) > 50 {
		respondError(w, http.StatusBadRequest, "username must be at most 50 characters")
		return
	}
	if req.YearOfStudy != nil && (*req.YearOfStudy < 1 || *req.YearOfStudy > 6) {
		respondError(w, http.StatusBadRequest, "year_of_study must be between 1 and 6")
		return
	}

	if req.YearOfStudy == nil {
		entryYear := int(email[1]-'0')*100 + int(email[2]-'0')*10 + int(email[3]-'0')
		req.YearOfStudy = yearOfStudy(entryYear, time.Now())
	}

	// display_name is NOT NULL in the schema; default it to the username
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = req.Username
	}

	// Hash password with bcrypt (cost 12 — good balance of speed vs security)
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		log.Printf("ERROR hashing password: %v", err)
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	// Insert into database — parameterized query prevents SQL injection.
	// Without an explicit department, use the one whose code is in the ID.
	user, err := scanUser(h.DB.QueryRow(
		r.Context(),
		`INSERT INTO "user" (email, username, password_hash, display_name, department_id, year_of_study)
		 VALUES ($1, $2, $3, $4,
		         COALESCE($5, (SELECT department_id FROM department
		                       WHERE student_id_code = substring($1::varchar, 5, 2))),
		         $6)
		 RETURNING `+userColumns,
		email, req.Username, string(hash), displayName,
		req.DepartmentID, req.YearOfStudy,
	))
	if err != nil {
		// Check for unique constraint violation (duplicate email or username)
		if isUniqueViolation(err) {
			respondError(w, http.StatusConflict, "email or username already taken")
			return
		}
		if isForeignKeyViolation(err) {
			respondError(w, http.StatusBadRequest, "unknown department_id")
			return
		}
		log.Printf("ERROR creating user: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create account")
		return
	}

	// Log the new user in right away so signup flows straight into the app
	if !h.issueToken(w, user.UserID) {
		return
	}

	respondJSON(w, http.StatusCreated, user)
}

// Login authenticates a user and sets a JWT cookie.
// POST /api/v1/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if !decodeJSON(w, r, &req) {
		return
	}

	if req.Email == "" || req.Password == "" {
		respondError(w, http.StatusBadRequest, "email and password are required")
		return
	}

	// Look up user by email
	var passwordHash string
	user, err := scanUser(h.DB.QueryRow(
		r.Context(),
		`SELECT `+userColumns+`, password_hash
		 FROM "user"
		 WHERE email = $1 AND is_active = true`,
		strings.ToLower(req.Email),
	), &passwordHash)
	if err != nil {
		// Don't reveal whether the email exists or the password is wrong
		respondError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	// Compare password against bcrypt hash
	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		respondError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	// Generate JWT and set cookie
	if !h.issueToken(w, user.UserID) {
		return
	}
	respondJSON(w, http.StatusOK, user)
}

// Logout clears the JWT cookie.
// POST /api/v1/auth/logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	middleware.ClearTokenCookie(w)
	respondJSON(w, http.StatusOK, map[string]string{"message": "logged out"})
}

// Me returns the currently authenticated user's profile.
// GET /api/v1/auth/me
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	user, err := scanUser(h.DB.QueryRow(
		r.Context(),
		`SELECT `+userColumns+` FROM "user" WHERE user_id = $1 AND is_active = true`,
		userID,
	))
	if err != nil {
		respondError(w, http.StatusNotFound, "user not found")
		return
	}

	respondJSON(w, http.StatusOK, user)
}

// issueToken generates a JWT for userID and sets it as an HTTP-only cookie.
// Returns false (after writing a 500) if signing fails.
func (h *AuthHandler) issueToken(w http.ResponseWriter, userID int) bool {
	token, err := middleware.GenerateToken(userID, h.JWTSecret, h.JWTExpiry)
	if err != nil {
		log.Printf("ERROR generating token: %v", err)
		respondError(w, http.StatusInternalServerError, "internal error")
		return false
	}
	middleware.SetTokenCookie(w, token, h.JWTExpiry)
	return true
}

// userColumns is the column list matching scanUser, shared by every
// query that returns a user so the two never drift apart.
const userColumns = `user_id, email, username, display_name, department_id,
	year_of_study, preferred_language, created_at, is_active, is_moderator,
	degree_level, entry_year`

// scanUser scans a row selected with userColumns. Extra destinations
// (e.g. password_hash for login) are scanned after the standard columns.
func scanUser(row pgx.Row, extra ...interface{}) (model.User, error) {
	var u model.User
	dest := append([]interface{}{
		&u.UserID, &u.Email, &u.Username, &u.DisplayName, &u.DepartmentID,
		&u.YearOfStudy, &u.PreferredLanguage, &u.CreatedAt, &u.IsActive, &u.IsModerator,
		&u.DegreeLevel, &u.EntryYear,
	}, extra...)
	err := row.Scan(dest...)
	return u, err
}
