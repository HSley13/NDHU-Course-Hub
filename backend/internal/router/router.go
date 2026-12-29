// Router wires every handler to its HTTP route using chi.
//
// Route structure:
//
//	/api/v1/
//	  auth/          — register, login, logout, me
//	  departments/   — browse departments, programs, courses
//	  enrollments/   — academic progress enrollment
//	  completions/   — course completion tracking
//	  categories/    — community board categories
//	  posts/         — community posts + comments
//	  comments/      — edit/delete comments
//	  courses/{code}/reviews — course reviews
//	  reviews/       — edit/delete reviews
//	  likes/         — like posts and comments
//	  reports/       — content moderation
//
// Middleware layers:
//  1. CORS — allows the React frontend to call the API
//  2. Rate limiter — per-IP throttle on auth endpoints
//  3. JWT auth — protects routes that need a logged-in user
package router

import (
	"net/http"

	"github.com/HSley13/ndhu-student-hub/internal/config"
	"github.com/HSley13/ndhu-student-hub/internal/handler"
	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/storage"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
)

// New creates and returns a fully-wired chi.Router.
// It takes the DB pool, app config, and the file store for uploads.
func New(db *pgxpool.Pool, cfg *config.Config, store storage.Store) chi.Router {
	r := chi.NewRouter()

	// ---- Global middleware ----

	// Built-in chi middleware: real client IP (from nginx's X-Real-IP),
	// logging, and panic recovery
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)

	// CORS — allow only the React frontend origin (FRONTEND_URL)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{cfg.FrontendURL},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true, // needed for HTTP-only cookies
		MaxAge:           300,
	}))

	// ---- Instantiate handlers ----
	authHandler := &handler.AuthHandler{DB: db, JWTSecret: cfg.JWTSecret, JWTExpiry: cfg.JWTExpiry}
	userHandler := &handler.UserHandler{DB: db}
	deptHandler := &handler.DepartmentHandler{DB: db}
	postHandler := &handler.PostHandler{DB: db}
	reviewHandler := &handler.ReviewHandler{DB: db}
	likeHandler := &handler.LikeHandler{DB: db}
	reportHandler := &handler.ReportHandler{DB: db}
	progressHandler := &handler.ProgressHandler{DB: db}
	plannerHandler := &handler.PlannerHandler{DB: db}
	auditHandler := &handler.AuditHandler{DB: db}
	bookmarkHandler := &handler.BookmarkHandler{DB: db}
	followHandler := &handler.FollowHandler{DB: db}
	moderationHandler := &handler.ModerationHandler{DB: db}
	mediaHandler := &handler.MediaHandler{DB: db, Store: store}

	// Auth middleware factory — validates JWT from HTTP-only cookie
	authMW := middleware.Auth(cfg.JWTSecret)
	// Optional variant for public reads that personalize for logged-in viewers
	optionalAuthMW := middleware.OptionalAuth(cfg.JWTSecret)

	// Rate limiter for auth endpoints: 5 requests/sec with burst of 10
	authLimiter := middleware.NewRateLimiter(5, 10)

	// ---- Routes ----
	r.Route("/api/v1", func(r chi.Router) {

		// === Auth (public, with rate limiting) ===
		r.Group(func(r chi.Router) {
			r.Use(authLimiter.Limit)
			r.Post("/auth/register", authHandler.Register)
			r.Post("/auth/login", authHandler.Login)
		})
		r.Post("/auth/logout", authHandler.Logout)

		// Auth — get current user (needs JWT)
		r.With(authMW).Get("/auth/me", authHandler.Me)

		// === User profile (auth required) ===
		r.Group(func(r chi.Router) {
			r.Use(authMW)
			r.Put("/users/me", userHandler.UpdateMe)
			r.Put("/users/me/language", userHandler.UpdateLanguage)
			r.Delete("/users/me", userHandler.DeactivateMe)
		})

		// === Departments / Programs / Courses (public) ===
		r.Get("/departments", deptHandler.ListDepartments)
		r.Get("/departments/{id}", deptHandler.GetDepartment)
		r.Get("/departments/{id}/programs", deptHandler.ListPrograms)
		r.Get("/programs/{id}", deptHandler.GetProgram)
		r.Get("/programs/{id}/courses", deptHandler.ListProgramCourses)
		r.Get("/courses", deptHandler.ListCourses)
		r.Get("/courses/{code}", deptHandler.GetCourse)
		r.With(optionalAuthMW).Get("/courses/{code}/prerequisites", plannerHandler.GetPrerequisites)

		// === Community Board Categories (public) ===
		r.Get("/categories", postHandler.ListCategories)
		r.With(authMW).Post("/categories", postHandler.CreateCategory)
		r.Get("/hashtags/trending", postHandler.TrendingHashtags)

		// === Posts (public read, auth write) ===
		r.With(optionalAuthMW).Get("/posts", postHandler.ListPosts)
		r.With(optionalAuthMW).Get("/posts/{id}", postHandler.GetPost)

		r.Group(func(r chi.Router) {
			r.Use(authMW)
			r.Post("/posts", postHandler.CreatePost)
			r.Post("/posts/{id}/repost", postHandler.Repost)
			r.Delete("/posts/{id}/repost", postHandler.Unrepost)
			r.Put("/posts/{id}", postHandler.UpdatePost)
			r.Delete("/posts/{id}", postHandler.DeletePost)

			// Comments under a post
			r.Post("/posts/{id}/comments", postHandler.CreateComment)
			r.Put("/comments/{id}", postHandler.UpdateComment)
			r.Delete("/comments/{id}", postHandler.DeleteComment)
		})

		// === Course Reviews (public read, auth write) ===
		r.With(optionalAuthMW).Get("/courses/{code}/reviews", reviewHandler.ListReviews)

		r.Group(func(r chi.Router) {
			r.Use(authMW)
			r.Post("/courses/{code}/reviews", reviewHandler.CreateReview)
			r.Put("/reviews/{id}", reviewHandler.UpdateReview)
			r.Delete("/reviews/{id}", reviewHandler.DeleteReview)
		})

		// === Photos and videos ===
		r.With(authMW).Post("/uploads", mediaHandler.Upload)
		r.With(authMW).Delete("/uploads/{id}", mediaHandler.DeleteUpload)
		r.With(optionalAuthMW).Get("/media/{key}", mediaHandler.Serve)

		// === Likes (auth required; counts come with posts and comments) ===
		r.With(authMW).Put("/likes/{type}/{id}", likeHandler.Like)
		r.With(authMW).Delete("/likes/{type}/{id}", likeHandler.Unlike)

		// === Reports (auth required for both) ===
		r.Group(func(r chi.Router) {
			r.Use(authMW)
			r.Post("/reports", reportHandler.CreateReport)
			r.Get("/reports", reportHandler.ListReports)
		})

		// === Moderation (moderators only) ===
		r.Group(func(r chi.Router) {
			r.Use(authMW, middleware.RequireModerator(db))
			r.Get("/moderation/reports", moderationHandler.ListQueue)
			r.Post("/moderation/decisions", moderationHandler.Decide)
			r.Delete("/categories/{id}", postHandler.DeleteCategory)
		})

		// === Academic Progress (auth required) ===
		r.Group(func(r chi.Router) {
			r.Use(authMW)

			// Enrollments
			r.Get("/enrollments", progressHandler.ListEnrollments)
			r.Post("/enrollments", progressHandler.CreateEnrollment)
			r.Post("/enrollments/core", progressHandler.EnrollCore)
			r.Delete("/enrollments/{id}", progressHandler.DeleteEnrollment)
			r.Get("/enrollments/{id}/progress", progressHandler.GetProgress)

			// Course completions
			r.Get("/completions", progressHandler.ListCompletions)
			r.Post("/completions", progressHandler.CreateCompletion)
			r.Put("/completions/{id}", progressHandler.UpdateCompletion)
			r.Delete("/completions/{id}", progressHandler.DeleteCompletion)

			// Course planning
			r.Get("/planner", plannerHandler.GetPlanner)
			r.Get("/audit", auditHandler.GetAudit)

			// Saved posts
			r.Get("/bookmarks", bookmarkHandler.ListBookmarks)
			r.Put("/bookmarks/{postID}", bookmarkHandler.SaveBookmark)
			r.Delete("/bookmarks/{postID}", bookmarkHandler.RemoveBookmark)

			// Followed courses
			r.Get("/follows", followHandler.ListFollows)
			r.Put("/courses/{code}/follow", followHandler.FollowCourse)
			r.Delete("/courses/{code}/follow", followHandler.UnfollowCourse)
			r.Get("/feed", followHandler.GetFeed)
		})
	})

	// Health check — useful for Docker HEALTHCHECK and load balancers
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	return r
}
