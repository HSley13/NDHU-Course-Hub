// Package middleware provides HTTP middleware for the chi router.
// This file implements JWT authentication.
//
// How JWT auth works in this app:
//   1. User logs in → backend creates a JWT containing user_id
//   2. JWT is sent back in an HTTP-only cookie (not localStorage — safer against XSS)
//   3. On every request, this middleware reads the cookie, validates the JWT,
//      and stashes the user_id into the request context
//   4. Handlers retrieve the user_id from context to know who's making the request
package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// contextKey is an unexported type for context keys in this package.
// Using a custom type prevents collisions with keys from other packages.
type contextKey string

const UserIDKey contextKey = "user_id"

// AuthMiddleware returns middleware that validates JWT from cookies.
// If the JWT is missing or invalid, it returns 401 Unauthorized.
//
// jwtSecret is the HMAC key used to sign and verify tokens.
func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Step 1: Read the JWT from the "token" cookie
			cookie, err := r.Cookie("token")
			if err != nil {
				http.Error(w, `{"error":"authentication required"}`, http.StatusUnauthorized)
				return
			}

			// Step 2: Parse and validate the token
			token, err := jwt.Parse(cookie.Value, func(t *jwt.Token) (interface{}, error) {
				// Verify the signing method is HMAC (prevents algorithm substitution attacks)
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, jwt.ErrSignatureInvalid
				}
				return []byte(jwtSecret), nil
			})
			if err != nil || !token.Valid {
				http.Error(w, `{"error":"invalid or expired token"}`, http.StatusUnauthorized)
				return
			}

			// Step 3: Extract user_id from the token claims
			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				http.Error(w, `{"error":"invalid token claims"}`, http.StatusUnauthorized)
				return
			}

			userIDFloat, ok := claims["user_id"].(float64)
			if !ok {
				http.Error(w, `{"error":"invalid user_id in token"}`, http.StatusUnauthorized)
				return
			}

			// Step 4: Stash user_id into request context for handlers to read
			ctx := context.WithValue(r.Context(), UserIDKey, int(userIDFloat))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserID extracts the authenticated user's ID from the request context.
// Returns 0 if not found (meaning the request wasn't authenticated).
func GetUserID(ctx context.Context) int {
	if id, ok := ctx.Value(UserIDKey).(int); ok {
		return id
	}
	return 0
}

// GenerateToken creates a signed JWT for the given user ID.
// The token expires after `expiry` duration.
//
// Claims included:
//   - user_id: the authenticated user's database ID
//   - exp: expiration timestamp
//   - iat: issued-at timestamp
func GenerateToken(userID int, secret string, expiry time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(expiry).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

// SetTokenCookie writes the JWT into an HTTP-only cookie.
//
// Why HTTP-only cookie instead of localStorage?
//   - HTTP-only cookies can't be read by JavaScript → immune to XSS
//   - Automatically sent with every request → no manual "Authorization" header needed
//   - SameSite=Lax prevents CSRF on GET requests; POST handlers validate origin
func SetTokenCookie(w http.ResponseWriter, token string, expiry time.Duration) {
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Path:     "/",
		HttpOnly: true,                // Can't be accessed by JavaScript
		Secure:   false,               // Set to true in production with HTTPS
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(expiry.Seconds()),
	})
}

// ClearTokenCookie removes the JWT cookie by setting MaxAge to -1.
func ClearTokenCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1, // tells the browser to delete the cookie
	})
}
