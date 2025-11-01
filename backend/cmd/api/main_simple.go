package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	
	"file-sharing-service/backend/internal/config"
	"file-sharing-service/backend/internal/handlers"
	"file-sharing-service/backend/internal/middleware"
	"file-sharing-service/backend/internal/repository"
	"file-sharing-service/backend/internal/services"
)

func main() {
	// Load configuration
	cfg := config.Load()
	
	// Initialize database
	db, err := repository.NewSQLiteDB(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	
	// Initialize repository
	fileRepo := repository.NewSimpleFileRepository(db)
	
	// Create schema if it doesn't exist
	if err := fileRepo.InitSchema(); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}
	
	// Initialize services
	fileService := services.NewSimpleFileService(fileRepo, cfg)
	
	// Initialize handlers
	fileHandler := handlers.NewSimpleFileHandler(fileService, cfg)
	
	// Setup router
	router := setupRouter(fileHandler, cfg)
	
	// Start cleanup routine
	go startCleanupRoutine(fileService)
	
	// Setup server
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	
	// Start server in goroutine
	go func() {
		log.Printf("🚀 Server started on port %s", cfg.Port)
		log.Printf("📁 Upload path: %s", cfg.UploadPath)
		log.Printf("🗄️  Database: %s", cfg.DatabasePath)
		
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()
	
	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	log.Println("Shutting down server...")
	
	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	
	log.Println("Server exited")
}

func setupRouter(fileHandler *handlers.SimpleFileHandler, cfg *config.Config) *chi.Mux {
	r := chi.NewRouter()
	
	// Middleware
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(60 * time.Second))
	
	// Security middleware
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.RateLimitHTTP(cfg.RateLimitPerMinute, cfg.RateLimitPerMinute))
	
	// CORS
	corsConfig := cors.New(cors.Options{
		AllowedOrigins: []string{"*"}, // In production, specify allowed origins
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders: []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	})
	r.Use(corsConfig.Handler)
	
	// Routes
	r.Get("/health", fileHandler.Health)
	
	// API routes
	r.Route("/api", func(r chi.Router) {
		r.Post("/upload", fileHandler.Upload)
		r.Get("/download/{token}", fileHandler.GetFileInfo) // Get file info for download page
		r.Get("/file/{token}", fileHandler.Download)         // Download file stream
	})
	
	// Public download page route (/d/:token) - SPA routing, frontend will handle
	r.Get("/d/{token}", func(w http.ResponseWriter, r *http.Request) {
		// In production, serve index.html and let frontend handle routing
		// In development, this should not be hit (Vite dev server handles it)
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`
			<!DOCTYPE html>
			<html lang="tr">
			<head>
				<meta charset="UTF-8">
				<meta name="viewport" content="width=device-width, initial-scale=1.0">
				<title>File Sharing - Dosya İndirme</title>
				<meta http-equiv="refresh" content="0;url=/?token=` + chi.URLParam(r, "token") + `">
			</head>
			<body>
				<p>Yönlendiriliyorsunuz... <a href="/?token=` + chi.URLParam(r, "token") + `">Tıklayın</a></p>
			</body>
			</html>
		`))
	})
	
	// Serve static files (uploads) if needed
	workDir, _ := os.Getwd()
	filesDir := http.Dir(workDir + "/uploads")
	FileServer(r, "/files", filesDir)
	
	return r
}

func startCleanupRoutine(fileService *services.SimpleFileService) {
	ticker := time.NewTicker(30 * time.Minute) // Run every 30 minutes
	defer ticker.Stop()
	
	for range ticker.C {
		log.Println("Running cleanup routine...")
		if err := fileService.CleanupExpiredFiles(); err != nil {
			log.Printf("Error cleaning up expired files: %v", err)
		}
		log.Println("Cleanup routine completed")
	}
}

// FileServer sets up a http.FileServer handler to serve static files from a http.Dir
func FileServer(r chi.Router, path string, root http.FileSystem) {
	if path != "/" && path[len(path)-1] != '/' {
		r.Get(path, http.RedirectHandler(path+"/", http.StatusMovedPermanently).ServeHTTP)
		path += "/"
	}
	path += "*"
	
	r.Get(path, func(w http.ResponseWriter, r *http.Request) {
		rctx := chi.RouteContext(r.Context())
		pathPrefix := strings.TrimSuffix(rctx.RoutePattern(), "/*")
		fs := http.StripPrefix(pathPrefix, http.FileServer(root))
		fs.ServeHTTP(w, r)
	})
}

