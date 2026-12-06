package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

<<<<<<< HEAD
<<<<<<< HEAD
	"sust-cse-portal/internal/attendance"
	"sust-cse-portal/internal/auth"
=======
>>>>>>> upstream/main
	"sust-cse-portal/internal/config"
	"sust-cse-portal/internal/db"
	"sust-cse-portal/internal/server"
)

func main() {
	log.Println("🎓 Starting SUST CSE Academic Management System API...")

<<<<<<< HEAD
	// 1. Load Configuration
=======
	"sust-cse-portal/internal/config"
	"sust-cse-portal/internal/db"
	"sust-cse-portal/internal/server"
)

func main() {
	log.Println("🎓 Starting SUST CSE Academic Management System API...")

>>>>>>> old/main
=======
>>>>>>> upstream/main
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("❌ Failed to load configuration: %v", err)
	}

<<<<<<< HEAD
<<<<<<< HEAD
	// 2. Connect to PostgreSQL
=======
>>>>>>> upstream/main
	database, err := db.Connect(cfg)
	if err != nil {
		log.Printf("⚠️ Warning: PostgreSQL connection failed (%v). Server will start in local persistent mode.", err)
	} else {
		defer database.Close()

<<<<<<< HEAD
		// Run Database Migrations
=======
	database, err := db.Connect(cfg)
	if err != nil {
		log.Printf("⚠️ Warning: PostgreSQL connection failed (%v). Server will start in local persistent mode.", err)
	} else {
		defer database.Close()

>>>>>>> old/main
=======
>>>>>>> upstream/main
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		migrationsDir := "migrations"
		if _, err := os.Stat(migrationsDir); os.IsNotExist(err) {
			migrationsDir = "../../migrations"
		}
<<<<<<< HEAD
<<<<<<< HEAD

=======
>>>>>>> old/main
=======
>>>>>>> upstream/main
		if err := database.RunMigrations(ctx, migrationsDir); err != nil {
			log.Printf("⚠️ Migration warning: %v", err)
		}
	}

<<<<<<< HEAD
<<<<<<< HEAD
	// 3. Initialize Services and Handlers
	var authHandler *auth.Handler
	if database != nil {
		authService := auth.NewService(database, cfg)
		authHandler = auth.NewHandler(authService)
	}
=======
	handler := server.NewRouter(cfg, database)
>>>>>>> upstream/main

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
<<<<<<< HEAD
		Handler:      r,
=======
	handler := server.NewRouter(cfg, database)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
>>>>>>> old/main
=======
		Handler:      handler,
>>>>>>> upstream/main
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("🚀 Server running on port %s (http://localhost:%s)", cfg.Port, cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("❌ HTTP server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("🛑 Shutting down server gracefully...")
<<<<<<< HEAD
<<<<<<< HEAD

=======
>>>>>>> old/main
=======
>>>>>>> upstream/main
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("❌ Server forced to shutdown: %v", err)
	}
<<<<<<< HEAD
<<<<<<< HEAD

=======
>>>>>>> old/main
=======
>>>>>>> upstream/main
	log.Println("✅ Server gracefully stopped. Goodbye!")
}
