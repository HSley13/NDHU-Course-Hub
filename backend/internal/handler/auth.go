// Auth handlers — registration, login, logout, and "who am I".
//
// Registration flow:
//   1. Validate email ends with @gms.ndhu.edu.tw
//   2. Hash password with bcrypt
//   3. INSERT into users table
//   4. Return the created user (without password hash)
//
// Login flow:
//   1. Look up user by email
//   2. Compare password against bcrypt hash
//   3. Generate JWT
//   4. Set JWT in HTTP-only cookie
package handler

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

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
//   - Email must end with @gms.ndhu.edu.tw (NDHU students only)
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

	// Validation: NDHU student email only
	if !strings.HasSuffix(strings.ToLower(req.Email), "@gms.ndhu.edu.tw") {
		respondError(w, http.StatusBadRequest, "email must end with @gms.ndhu.edu.tw")
		return
	}

	// Validation: password strength (at least 8 characters)
	if len(req.Password) < 8 {
		respondError(w, http.StatusBadRequest, "password must be at least 8 characters")
		return
	}

	// Hash password with bcrypt (cost 12 — good balance of speed vs security)
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		log.Printf("ERROR hashing password: %v", err)
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	// Insert into database — parameterized query prevents SQL injection
	var user model.User
	err = h.DB.QueryRow(
		context.Background(),
		`INSERT INTO "user" (email, username, password_hash, display_name)
		 VALUES ($1, $2, $3, $4)
		 RETURNING user_id, email, username, display_name, preferred_language, created_at, is_active`,
		strings.ToLower(req.Email), req.Username, string(hash), req.DisplayName,
	).Scan(
		&user.UserID, &user.Email, &user.Username,
		&user.DisplayName, &user.PreferredLanguage, &user.CreatedAt, &user.IsActive,
	)
	if err != nil {
		// Check for unique constraint violation (duplicate email or username)
		if strings.Contains(err.Error(), "duplicate key") {
			respondError(w, http.StatusConflict, "email or username already taken")
			return
		}
		log.Printf("ERROR creating user: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create account")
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
	var user model.User
	err := h.DB.QueryRow(
		context.Background(),
		`SELECT user_id, email, username, password_hash, display_name,
		        preferred_language, created_at, is_active
		 FROM "user"
		 WHERE email = $1 AND is_active = true`,
		strings.ToLower(req.Email),
	).Scan(
		&user.UserID, &user.Email, &user.Username, &user.PasswordHash,
		&user.DisplayName, &user.PreferredLanguage, &user.CreatedAt, &user.IsActive,
	)
	if err != nil {
		// Don't reveal whether the email exists or the password is wrong
		respondError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	// Compare password against bcrypt hash
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		respondError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	// Generate JWT and set cookie
	token, err := middleware.GenerateToken(user.UserID, h.JWTSecret, h.JWTExpiry)
	if err != nil {
		log.Printf("ERROR generating token: %v", err)
		respondError(w, http.StatusInternalServerError, "internal error")
		return
	}

	middleware.SetTokenCookie(w, token, h.JWTExpiry)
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

	var user model.User
	err := h.DB.QueryRow(
		context.Background(),
		`SELECT user_id, email, username, display_name, department_id,
		        year_of_study, preferred_language, created_at, is_active
		 FROM "user"
		 WHERE user_id = $1`,
		userID,
	).Scan(
		&user.UserID, &user.Email, &user.Username, &user.DisplayName,
		&user.DepartmentID, &user.YearOfStudy, &user.PreferredLanguage,
		&user.CreatedAt, &user.IsActive,
	)
	if err != nil {
		respondError(w, http.StatusNotFound, "user not found")
		return
	}

	respondJSON(w, http.StatusOK, user)
}
