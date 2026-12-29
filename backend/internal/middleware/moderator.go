package middleware

import (
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

// RequireModerator rejects requests from users who are not moderators.
// It must run after Auth, which puts the user_id into the context.
//
// The flag is read from the database on every request instead of being
// put into the JWT, so revoking it (or deactivating the account) takes
// effect immediately rather than when the token expires.
func RequireModerator(db *pgxpool.Pool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var isModerator bool
			err := db.QueryRow(r.Context(),
				`SELECT EXISTS (SELECT 1 FROM "user"
				                WHERE user_id = $1 AND is_active AND is_moderator)`,
				GetUserID(r.Context()),
			).Scan(&isModerator)
			if err != nil {
				log.Printf("ERROR checking moderator: %v", err)
				writeJSONError(w, http.StatusInternalServerError, "failed to check permissions")
				return
			}
			if !isModerator {
				writeJSONError(w, http.StatusForbidden, "moderators only")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
