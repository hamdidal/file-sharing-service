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
	cfg := config.Load()
	
	db, err := repository.NewSQLiteDB(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	
	fileRepo := repository.NewSimpleFileRepository(db)
	
	if err := fileRepo.InitSchema(); err != nil {
		log.Fatalf("Failed to initialize schema: %v", err)
	}
	
	fileService := services.NewSimpleFileService(fileRepo, cfg)
	
	fileHandler := handlers.NewSimpleFileHandler(fileService, cfg)
	
	router := setupRouter(fileHandler, cfg)
	
	go startCleanupRoutine(fileService)
	
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	
	go func() {
		log.Printf("🚀 Server started on port %s", cfg.Port)
		log.Printf("📁 Upload path: %s", cfg.UploadPath)
		log.Printf("🗄️  Database: %s", cfg.DatabasePath)
		
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()
	
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	log.Println("Shutting down server...")
	
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	
	log.Println("Server exited")
}

func setupRouter(fileHandler *handlers.SimpleFileHandler, cfg *config.Config) *chi.Mux {
	r := chi.NewRouter()
	
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(60 * time.Second))
	
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.RateLimitHTTP(cfg.RateLimitPerMinute, cfg.RateLimitPerMinute))
	
	corsConfig := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders: []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	})
	r.Use(corsConfig.Handler)
	
	r.Get("/health", fileHandler.Health)
	
	r.Route("/api", func(r chi.Router) {
		r.Post("/upload", fileHandler.Upload)
		r.Get("/download/{token}", fileHandler.GetFileInfo)
		r.Get("/file/{token}", fileHandler.Download)
	})
	
	r.Get("/d/{token}", func(w http.ResponseWriter, r *http.Request) {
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
	
	workDir, _ := os.Getwd()
	filesDir := http.Dir(workDir + "/uploads")
	FileServer(r, "/files", filesDir)
	
	return r
}

func startCleanupRoutine(fileService *services.SimpleFileService) {
	ticker := time.NewTicker(30 * time.Minute)
	defer ticker.Stop()
	
	for range ticker.C {
		log.Println("Running cleanup routine...")
		if err := fileService.CleanupExpiredFiles(); err != nil {
			log.Printf("Error cleaning up expired files: %v", err)
		}
		log.Println("Cleanup routine completed")
	}
}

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

