package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"sust-cse-portal/internal/admin"
	"sust-cse-portal/internal/auth"
	"sust-cse-portal/internal/classroom"
	"sust-cse-portal/internal/config"
	"sust-cse-portal/internal/cr"
	"sust-cse-portal/internal/db"
	"sust-cse-portal/internal/discussion"
	"sust-cse-portal/internal/labbooking"
	customMiddleware "sust-cse-portal/internal/middleware"
	"sust-cse-portal/internal/notice"
	"sust-cse-portal/internal/reset"
	"sust-cse-portal/internal/resultpub"
	"sust-cse-portal/internal/routine"
	"sust-cse-portal/internal/utils"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

// NewRouter: pura Chi router banay, server (cmd/server) ar Netlify
// Function (cmd/netlify) duijon i eta use kore.
func NewRouter(cfg *config.Config, database *db.DB) http.Handler {
	// auth storage: PostgreSQL thakle oita, na hole file e save hoya memory store
	// (folder e likha na gele /tmp).
	var authStore auth.Store
	dataDir := cfg.DataDir
	if database != nil {
		pgStore := auth.NewPostgresStore(database)
		// production e prothom start: amra duijon (CSE 23) ar developer.
		if _, err := pgStore.FindByLogin(context.Background(), "2023331020"); errors.Is(err, auth.ErrUserNotFound) {
			auth.SeedDemoStudents(context.Background(), pgStore)
		}
		// teacher account shudhu secret TEACHER_PASSWORD thakle, public default kokhono na.
		if cfg.TeacherPassword != "" {
			auth.SeedTeachers(context.Background(), pgStore, cfg.TeacherPassword)
		}
		auth.SeedDemoAdmin(context.Background(), pgStore, cfg.AdminPassword) // Day 8
		authStore = pgStore
	} else {
		if err := os.MkdirAll(dataDir, 0o755); err != nil {
			dataDir = filepath.Join(os.TempDir(), "sust_cse_data")
		}
		storeFile := filepath.Join(dataDir, "auth_store.json")
		teacherPassword := cfg.TeacherPassword
		if teacherPassword == "" {
			teacherPassword = "Teacher@123" // shudhu local computer e
		}
		log.Printf("Using local auth store (%s). Students Password@123, teachers %s.", storeFile, teacherPassword)
		memStore := auth.NewPersistentMemoryStore(storeFile)
		auth.SeedDemoStudents(context.Background(), memStore)
		auth.SeedTeachers(context.Background(), memStore, teacherPassword)
		auth.SeedDemoAdmin(context.Background(), memStore, cfg.AdminPassword) // Day 8: admin@sust.edu
		authStore = memStore
	}

	authService := auth.NewService(authStore, cfg)
	authHandler := auth.NewHandler(authService)
	// Afif: nije register kora notun student batch er CR approve na kora porjonto opekkha kore.
	authService.EnableApproval(cfg.CRRegNos)
	requireJWT := customMiddleware.AuthMiddleware(cfg)

	// Usama: CR developer (admin) thik kore, ba CR election diye.
	// CR list database e; sob service crService.IsCR jiggesh kore.
	var crStore cr.Store
	if database != nil {
		crStore = cr.NewPostgresStore(database)
	} else {
		crStore = cr.NewMemoryStore(filepath.Join(dataDir, "cr.json"))
	}
	crService := cr.NewService(crStore, auth.RunningBatches, func(ctx context.Context, regNo string) (cr.Student, bool) {
		u, err := authStore.FindByLogin(ctx, regNo)
		if err != nil || u.Role != "student" || u.Student == nil {
			return cr.Student{}, false
		}
		return cr.Student{RegNo: u.Student.RegNo, Name: u.Student.FullName, Approved: !u.Pending}, true
	})
	crService.SeedDefaults(context.Background(), cfg.CRRegNos) // shudhu prothom CR; pore developer bodlay
	crHandler := cr.NewHandler(crService)
	authService.SetCRChecker(crService.IsCR)

	routineService := routine.NewService()
	routineHandler := routine.NewHandler(routineService)

	studentName := func(ctx context.Context, userID string) string {
		u, err := authStore.FindByID(ctx, userID)
		switch {
		case err != nil:
			return ""
		case u.Student != nil:
			return u.Student.FullName
		case u.Teacher != nil: // Day 7: teacher er o nam ase
			return u.Teacher.FullName
		}
		return ""
	}

	// Day 6 (Afif): notice board - live e Postgres, local e JSON file.
	var noticeStore notice.Store
	var otpStore reset.Store
	if database != nil {
		noticeStore = notice.NewPostgresStore(database)
		otpStore = reset.NewPostgresStore(database)
	} else {
		noticeStore = notice.NewMemoryStore(filepath.Join(dataDir, "notices.json"))
		otpStore = reset.NewMemoryStore()
	}
	notice.SeedDemoNotices(context.Background(), noticeStore)
	noticeService := notice.NewService(noticeStore, cfg.CRRegNos, auth.RunningBatches)
	noticeService.SetCRChecker(crService.IsCR)
	noticeHandler := notice.NewHandler(noticeService, studentName)

	// Afif: result PDF link. publish korle oi batch e notice o jay.
	var resultStore resultpub.Store
	if database != nil {
		resultStore = resultpub.NewPostgresStore(database)
	} else {
		resultStore = resultpub.NewMemoryStore(filepath.Join(dataDir, "results.json"))
	}
	resultService := resultpub.NewService(resultStore, auth.RunningBatches,
		func(ctx context.Context, c resultpub.Caller, p resultpub.Published) error {
			title := []rune("Result published: " + p.Title)
			if len(title) > 150 {
				title = title[:150]
			}
			_, err := noticeService.Create(ctx, notice.Author{UserID: c.UserID, Role: c.Role, Name: c.Name},
				notice.CreateRequest{
					Title:       string(title),
					Content:     "The result \"" + p.Title + "\" has been published. Open the PDF: " + p.PDFURL,
					Category:    "Academic",
					TargetBatch: p.Batch,
				})
			return err
		})
	resultHandler := resultpub.NewHandler(resultService, studentName)

	// Day 7 (Afif): Teacher Panel (attendance + class update) ar student er "My Class".
	var classStore classroom.Store
	if database != nil {
		classStore = classroom.NewPostgresStore(database)
	} else {
		classStore = classroom.NewMemoryStore(filepath.Join(dataDir, "classroom.json"))
	}
	classRoster := func(ctx context.Context, batch string) ([]classroom.Student, error) {
		users, err := authStore.ListStudents(ctx, batch)
		if err != nil {
			return nil, err
		}
		list := make([]classroom.Student, 0, len(users))
		for _, u := range users {
			if u.Student != nil {
				list = append(list, classroom.Student{RegNo: u.Student.RegNo, Name: u.Student.FullName})
			}
		}
		return list, nil
	}
	classService := classroom.NewService(classStore, classroom.DefaultOfferings, classRoster)
	// Afif: developer approved teacher der course dey (protibochor bodlay).
	var allocStore classroom.AllocationStore
	if database != nil {
		allocStore = classroom.NewPostgresAllocationStore(database)
	} else {
		allocStore = classroom.NewMemoryAllocationStore(filepath.Join(dataDir, "course_allocation.json"))
	}
	classService.SetAllocations(allocStore, func(ctx context.Context) ([]classroom.Teacher, error) {
		users, err := authStore.ListUsers(ctx)
		if err != nil {
			return nil, err
		}
		list := []classroom.Teacher{}
		for _, u := range users {
			if u.Role == "teacher" && !u.Pending && u.Teacher != nil {
				list = append(list, classroom.Teacher{Email: u.Email, Name: u.Teacher.FullName})
			}
		}
		return list, nil
	})
	// Afif: teacher course e register na kora student soray.
	if database != nil {
		classService.SetRemovals(classroom.NewPostgresRemovalStore(database))
	} else {
		classService.SetRemovals(classroom.NewMemoryRemovalStore(filepath.Join(dataDir, "course_removals.json")))
	}
	classHandler := classroom.NewHandler(classService, func(ctx context.Context, userID string) (string, string) {
		if u, err := authStore.FindByID(ctx, userID); err == nil {
			return u.Email, studentName(ctx, userID)
		}
		return "", ""
	})

	adminHandler := admin.NewHandler(authStore) // Day 8 (Afif)

	// Day 6 (Usama): password reset OTP er mailer.
	// SMTP set ase                -> asol email
	// development, SMTP nai      -> OTP server log e print, dev_otp hisabe ferot
	// production, SMTP nai       -> feature bondho (503), OTP kokhono leak hoy na
	var mailer reset.Mailer
	devOTP := false
	switch {
	case cfg.SMTPHost != "":
		mailer = reset.SMTPMailer{Host: cfg.SMTPHost, Port: cfg.SMTPPort, User: cfg.SMTPUser, Password: cfg.SMTPPassword, From: cfg.SMTPFrom}
	case cfg.Env != "production":
		mailer = reset.LogMailer{}
		devOTP = true
	}
	resetService := reset.NewService(authStore, otpStore, mailer, cfg.JWTSecret, devOTP)
	resetService.SetResetLinkBase(cfg.FrontendURL) // Afif: email e ek click er reset link
	resetHandler := reset.NewHandler(resetService)
	// Afif: same mailer signup er email code o pathay. mailer na thakle code chara i signup.
	if mailer != nil {
		authService.EnableSignupOTP(mailer, devOTP)
	}

	// Day 7 (Usama): CR Panel - lab booking (Lab 630/303/304) + class discussion.
	var labStore labbooking.Store
	var chatStore discussion.Store
	if database != nil {
		labStore = labbooking.NewPostgresStore(database)
		chatStore = discussion.NewPostgresStore(database)
	} else {
		labStore = labbooking.NewMemoryStore(filepath.Join(dataDir, "lab_bookings.json"))
		chatStore = discussion.NewMemoryStore(filepath.Join(dataDir, "discussion.json"))
	}
	labService := labbooking.NewService(labStore, cfg.CRRegNos, auth.RunningBatches)
	labService.SetCRChecker(crService.IsCR)
	labHandler := labbooking.NewHandler(labService, studentName)
	chatService := discussion.NewService(chatStore, cfg.CRRegNos, auth.RunningBatches)
	chatService.SetCRChecker(crService.IsCR)
	chatHandler := discussion.NewHandler(chatService, studentName)

	// Go te nijer lekha token-bucket rate limiter (middleware/ratelimit.go)
	authRateLimiter := customMiddleware.NewIPRateLimiter(cfg.RateLimitAuthPerMin, 5)
	apiRateLimiter := customMiddleware.NewIPRateLimiter(cfg.RateLimitAPIPerMin, 60)
	// Day 6: notice post IP prti minute e 10 ta (burst 3), spam atkate.
	noticePostLimiter := customMiddleware.NewIPRateLimiter(10, 3)
	// Day 7: teacher er write (attendance, push) IP prti minute e 20 ta (burst 5).
	teacherWriteLimiter := customMiddleware.NewIPRateLimiter(20, 5)
	// Day 7 (Usama): lab booking 10/min (burst 3), chat message 20/min (burst 5), IP prti.
	labBookLimiter := customMiddleware.NewIPRateLimiter(10, 3)
	chatPostLimiter := customMiddleware.NewIPRateLimiter(20, 5)
	// Afif: refresh/logout er alada, ektu dhila limit. page refresh e ekta
	// refresh call hoy, tai kora login limit (5/min) e koyekbar refresh korlei
	// logout hoye jeto. refresh token lomba random sign kora JWT, guess kora
	// jay na; kora limit login, signup ar password reset e i thake.
	sessionLimiter := customMiddleware.NewIPRateLimiter(60, 20)

	r := chi.NewRouter()
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(customMiddleware.SecurityHeadersMiddleware)
	r.Use(customMiddleware.BodyLimitMiddleware(1024 * 1024)) // 1MB body limit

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

		// Day 6 (Afif): notice board. sob route e valid JWT lage; ke post korte pare
		// (nijer batch er CR / teacher / admin) ta notice.Service.PermissionsFor thik kore.
		api.Route("/notices", func(noticeRouter chi.Router) {
			noticeRouter.Use(requireJWT)
			noticeRouter.Get("/", noticeHandler.List)
			noticeRouter.Get("/permissions", noticeHandler.Permissions)
			noticeRouter.With(customMiddleware.RateLimitMiddleware(noticePostLimiter)).Post("/", noticeHandler.Create)
			noticeRouter.Delete("/{id}", noticeHandler.Delete)
		})

		// Day 7 (Afif): Teacher Panel + student "My Class".
		// RequireRoles prothom gate (role); classroom.Service.ownedOffering
		// ditiyo gate (ei teacher ki asholei EI course er teacher?).
		api.Route("/classroom", func(cr chi.Router) {
			cr.Use(requireJWT)
			cr.With(customMiddleware.RequireRoles("student")).Get("/me", classHandler.StudentOverview)

			cr.Route("/teacher", func(t chi.Router) {
				t.Use(customMiddleware.RequireRoles("teacher", "admin"))
				t.Get("/offerings", classHandler.MyOfferings)
				t.Get("/offerings/{id}/roster", classHandler.Roster)
				t.Get("/offerings/{id}/report", classHandler.Report)
				t.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Post("/offerings/{id}/attendance", classHandler.MarkAttendance)
				t.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Post("/offerings/{id}/posts", classHandler.CreatePost)
				t.Delete("/posts/{postID}", classHandler.DeletePost)
				t.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Post("/offerings/{id}/students/{reg}/remove", classHandler.RemoveStudent)
				t.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Post("/offerings/{id}/students/{reg}/restore", classHandler.RestoreStudent)
			})

			// Afif: course allocation, shudhu developer (admin).
			cr.Route("/allocations", func(al chi.Router) {
				al.Use(customMiddleware.RequireRoles("admin"))
				al.Get("/", classHandler.Allocations)
				al.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Put("/{id}", classHandler.Allocate)
			})
		})

		// Day 8 (Afif): Admin Panel. shudhu role "admin" dhukte pare.
		api.Route("/admin", func(ad chi.Router) {
			ad.Use(requireJWT, customMiddleware.RequireRoles("admin"))
			ad.Get("/overview", adminHandler.Overview)
			ad.Get("/users", adminHandler.Users)
			ad.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Post("/users/{id}/unlock", adminHandler.Unlock)
		})

		// Afif: notun student er CR approval. ke approve korte pare (nijer batch er CR / admin)
		// ta auth.Service JWT theke check kore, request theke na.
		api.Route("/approvals", func(ap chi.Router) {
			ap.Use(requireJWT)
			ap.Get("/", authHandler.PendingStudents)
			ap.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Post("/{id}/approve", authHandler.ApproveStudent)
			ap.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Post("/{id}/reject", authHandler.RejectStudent)
		})

		// Afif: CR (nijer batch) ba developer ekjon ekjon kore student add kore.
		api.Route("/batch-students", func(bs chi.Router) {
			bs.Use(requireJWT)
			bs.Get("/", authHandler.BatchStudents)
			bs.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Post("/", authHandler.AddStudent)
			bs.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Put("/{reg}", authHandler.RenameStudent)
		})

		// Afif: result publish (PDF link) ar protita student er nijer result note.
		api.Route("/results", func(rr chi.Router) {
			rr.Use(requireJWT)
			rr.Get("/", resultHandler.List)
			rr.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Post("/", resultHandler.Publish)
			rr.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Delete("/{id}", resultHandler.Delete)
			rr.Get("/my-notes", resultHandler.MyNotes)
			rr.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Put("/my-notes", resultHandler.SaveMyNotes)
		})

		// Usama: CR management + CR election. developer er kaj e cr.Service role "admin"
		// check kore; student shudhu nijer batch er election e vote dey.
		api.Route("/cr", func(c chi.Router) {
			c.Use(requireJWT)
			c.Get("/batches", crHandler.ListCRs)
			c.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Put("/batches/{batch}", crHandler.SetCR)
			c.Get("/elections", crHandler.ListElections)
			c.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Post("/elections", crHandler.OpenElection)
			c.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Post("/elections/{id}/close", crHandler.CloseElection)
			c.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Post("/elections/{id}/appoint", crHandler.AppointWinner)
			c.With(customMiddleware.RateLimitMiddleware(teacherWriteLimiter)).Delete("/elections/{id}", crHandler.DeleteElection)
			c.Get("/my-election", crHandler.MyElection)
			c.With(customMiddleware.RateLimitMiddleware(chatPostLimiter)).Post("/elections/{id}/vote", crHandler.Vote)
		})

		// Day 7 (Usama): CR Panel. login kora sobai lab schedule DEKHTE pare;
		// ke book korte pare (nijer batch er CR / teacher) ta labbooking.PermissionsFor thik kore.
		api.Route("/labs", func(lr chi.Router) {
			lr.Use(requireJWT)
			lr.Get("/", labHandler.Day)
			lr.Get("/permissions", labHandler.Permissions)
			lr.With(customMiddleware.RateLimitMiddleware(labBookLimiter)).Post("/bookings", labHandler.Book)
			lr.Delete("/bookings/{id}", labHandler.Cancel)
		})

		// Day 7 (Usama): class discussion. ke kon channel e jete pare ta discussion.Service check kore.
		api.Route("/discussion", func(dr chi.Router) {
			dr.Use(requireJWT)
			dr.Get("/channels", chatHandler.Channels)
			dr.Get("/channels/{channel}/messages", chatHandler.Messages)
			dr.With(customMiddleware.RateLimitMiddleware(chatPostLimiter)).Post("/channels/{channel}/messages", chatHandler.Post)
			dr.Delete("/messages/{id}", chatHandler.Delete)
		})

		api.Route("/auth", func(authRouter chi.Router) {
			authRouter.Get("/google/config", authHandler.GoogleConfig)
			authRouter.Get("/signup/config", authHandler.SignupConfig)

			authRouter.Group(func(public chi.Router) {
				public.Use(customMiddleware.RateLimitMiddleware(authRateLimiter))
				public.Post("/signup", authHandler.Signup)
				public.Post("/signup/send-code", authHandler.SendSignupCode) // email OTP (Afif)
				public.Post("/teacher-signup", authHandler.TeacherSignup)    // Afif: developer er jonno opekkha kore
				public.Post("/login", authHandler.Login)
				public.Post("/google", authHandler.GoogleLogin)
				public.Post("/forgot-password", resetHandler.ForgotPassword) // Day 6 (Usama)
				public.Post("/reset-password", resetHandler.ResetPassword)   // Day 6 (Usama)
			})

			authRouter.Group(func(session chi.Router) {
				session.Use(customMiddleware.RateLimitMiddleware(sessionLimiter))
				session.Post("/refresh", authHandler.Refresh)
				session.Post("/logout", authHandler.Logout)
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
