package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"sust-cse-portal/internal/attendance"
	"sust-cse-portal/internal/auth"
	"sust-cse-portal/internal/config"
	"sust-cse-portal/internal/course"
	"sust-cse-portal/internal/db"
	customMiddleware "sust-cse-portal/internal/middleware"
	"sust-cse-portal/internal/notice"
	"sust-cse-portal/internal/routine"
	"sust-cse-portal/internal/utils"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// NewRouter builds the complete Chi HTTP router shared by the standalone server
// (cmd/server) and the serverless Netlify Function entrypoint (cmd/netlify).
func NewRouter(cfg *config.Config, database *db.DB) http.Handler {
	// Auth storage: PostgreSQL if connected, otherwise a persistent file-backed
	// in-memory store (falling back to /tmp if the working dir is read-only).
	var authStore auth.Store
	dataDir := cfg.DataDir
	if database != nil {
		pgStore := auth.NewPostgresStore(database)
		// Ensure demo accounts across batches 21-25 exist on first production deploy
		if _, err := pgStore.FindByLogin(context.Background(), "2023331020"); errors.Is(err, auth.ErrUserNotFound) {
			auth.SeedDemoStudents(context.Background(), pgStore)
		}
		authStore = pgStore
	} else {
		if err := os.MkdirAll(dataDir, 0o755); err != nil {
			dataDir = filepath.Join(os.TempDir(), "sust_cse_data")
		}
		storeFile := filepath.Join(dataDir, "auth_store.json")
		log.Printf("⚠️ Using persistent local auth store (%s). Demo students seeded across batches 21-25 (password: Password@123).", storeFile)
		memStore := auth.NewPersistentMemoryStore(storeFile)
		auth.SeedDemoStudents(context.Background(), memStore)
		authStore = memStore
	}

	authService := auth.NewService(authStore, cfg)
	authHandler := auth.NewHandler(authService)
	requireJWT := customMiddleware.AuthMiddleware(cfg)

	routineService := routine.NewService()
	routineHandler := routine.NewHandler(routineService)

	courseService := course.NewService()
	courseHandler := course.NewHandler(courseService)

	studentName := func(ctx context.Context, userID string) string {
		if u, err := authStore.FindByID(ctx, userID); err == nil && u.Student != nil {
			return u.Student.FullName
		}
		return ""
	}

	attendanceService := attendance.NewService()
	attendanceHandler := attendance.NewHandler(attendanceService, studentName)

	// Day 6 (Afif): notice board — Postgres in production, JSON file locally.
	var noticeStore notice.Store
	if database != nil {
		noticeStore = notice.NewPostgresStore(database)
	} else {
		noticeStore = notice.NewMemoryStore(filepath.Join(dataDir, "notices.json"))
	}
	notice.SeedDemoNotices(context.Background(), noticeStore)
	noticeHandler := notice.NewHandler(notice.NewService(noticeStore, cfg.CRRegNos, auth.RunningBatches), studentName)

	// Token-bucket rate limiters written from scratch in Go (middleware/ratelimit.go)
	authRateLimiter := customMiddleware.NewIPRateLimiter(cfg.RateLimitAuthPerMin, 5)
	apiRateLimiter := customMiddleware.NewIPRateLimiter(cfg.RateLimitAPIPerMin, 60)
	// Day 6: posting notices is limited to 10 per minute per IP (burst 3) to stop spam.
	noticePostLimiter := customMiddleware.NewIPRateLimiter(10, 3)

	r := chi.NewRouter()
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(customMiddleware.SecurityHeadersMiddleware)
	r.Use(customMiddleware.BodyLimitMiddleware(1024 * 1024)) // 1MB payload limit

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link", "Retry-After", "X-RateLimit-Limit", "X-RateLimit-Remaining"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Route("/api/v1", func(api chi.Router) {
		api.Use(customMiddleware.RateLimitMiddleware(apiRateLimiter))

		api.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			dbStatus := "connected"
			if database == nil {
				dbStatus = "local_persistent_store"
			}
			utils.Success(w, http.StatusOK, "SUST CSE Academic Management System API is operational", map[string]interface{}{
				"status":         "healthy",
				"database":       dbStatus,
				"active_batches": auth.RunningBatches,
				"google_oauth":   authService.GoogleConfig(),
				"timestamp":      time.Now().Format(time.RFC3339),
				"version":        "1.1.0",
			})
		})

		api.Route("/routines", func(routineRouter chi.Router) {
			routineRouter.Get("/", routineHandler.GetDayRoutine)
			routineRouter.Get("/weekly", routineHandler.GetWeeklyGrid)
			routineRouter.Get("/current", routineHandler.GetCurrentClass)
			routineRouter.Get("/rooms", routineHandler.GetRoomAvailability)
			routineRouter.Get("/check-room", routineHandler.CheckRoomConflict)
		})

		api.Route("/courses", func(courseRouter chi.Router) {
			courseRouter.Get("/", courseHandler.GetCourses)
			courseRouter.Get("/analytics", courseHandler.GetAnalytics)
			courseRouter.Post("/prerequisites/check", courseHandler.CheckPrerequisites)
			courseRouter.Get("/details/{code}", courseHandler.GetCourseDetails)
			courseRouter.Get("/assignments", courseHandler.GetAssignments)
			courseRouter.With(requireJWT, customMiddleware.RequireRoles("student")).
				Post("/assignments/submit", courseHandler.SubmitAssignment)
			courseRouter.Get("/{code}", courseHandler.GetCourseByCode)
		})

		api.Route("/attendance", func(attRouter chi.Router) {
			attRouter.Use(requireJWT, customMiddleware.RequireRoles("student"))
			attRouter.Get("/", attendanceHandler.GetStudentAttendance)
			attRouter.Get("/safebunk", attendanceHandler.AnalyzeSafeBunk)
		})

		// Day 6 (Afif): notice board. Every route needs a valid JWT; who may post
		// (CR of own batch / teacher / admin) is decided in notice.Service.PermissionsFor.
		api.Route("/notices", func(noticeRouter chi.Router) {
			noticeRouter.Use(requireJWT)
			noticeRouter.Get("/", noticeHandler.List)
			noticeRouter.Get("/permissions", noticeHandler.Permissions)
			noticeRouter.With(customMiddleware.RateLimitMiddleware(noticePostLimiter)).Post("/", noticeHandler.Create)
			noticeRouter.Delete("/{id}", noticeHandler.Delete)
		})

		api.Route("/auth", func(authRouter chi.Router) {
			authRouter.Get("/google/config", authHandler.GoogleConfig)

			authRouter.Group(func(public chi.Router) {
				public.Use(customMiddleware.RateLimitMiddleware(authRateLimiter))
				public.Post("/signup", authHandler.Signup)
				public.Post("/login", authHandler.Login)
				public.Post("/google", authHandler.GoogleLogin)
				public.Post("/refresh", authHandler.Refresh)
				public.Post("/logout", authHandler.Logout)
			})

			authRouter.Group(func(private chi.Router) {
				private.Use(requireJWT)
				private.Get("/me", authHandler.Me)
				private.Put("/profile", authHandler.UpdateProfile)
				private.Get("/students", authHandler.ListStudents)
				private.Post("/change-password", authHandler.ChangePassword)
			})
		})
	})

	return r
}
