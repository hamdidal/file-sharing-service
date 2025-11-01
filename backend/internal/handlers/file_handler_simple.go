package handlers

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"file-sharing-service/backend/internal/config"
	"file-sharing-service/backend/internal/models"
	"file-sharing-service/backend/internal/services"
)

type SimpleFileHandler struct {
	service  *services.SimpleFileService
	config   *config.Config
}

func NewSimpleFileHandler(service *services.SimpleFileService, cfg *config.Config) *SimpleFileHandler {
	return &SimpleFileHandler{service: service, config: cfg}
}

func (h *SimpleFileHandler) getFrontendHost(r *http.Request) string {
	return "http://localhost:3000"
}

func (h *SimpleFileHandler) Upload(w http.ResponseWriter, r *http.Request) {
	// Parse multipart form
	err := r.ParseMultipartForm(1024 * 1024 * 100) // 100MB max memory
	if err != nil {
		http.Error(w, "failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Get file from form
	fileHeader := r.MultipartForm.File["file"]
	if len(fileHeader) == 0 {
		http.Error(w, "no file provided", http.StatusBadRequest)
		return
	}

	// Upload file
	uploadedFile, err := h.service.UploadFile(fileHeader[0])
	if err != nil {
		http.Error(w, "failed to upload file: "+err.Error(), http.StatusInternalServerError)
		return
	}

	frontendHost := h.getFrontendHost(r)
	downloadURL := fmt.Sprintf("%s/d/%s", frontendHost, uploadedFile.Token)

	response := models.UploadResponse{
		Success: true,
	}
	response.Data.ID = uploadedFile.Token
	response.Data.DownloadURL = downloadURL
	response.Data.ExpiresAt = uploadedFile.ExpiryDate.Format(time.RFC3339)
	response.Data.Filename = uploadedFile.OriginalName
	response.Data.Size = uploadedFile.FileSize

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	jsonResponse(w, response)
}

func (h *SimpleFileHandler) GetFileInfo(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	
	if token == "" {
		errorResponse(w, "token is required", http.StatusBadRequest)
		return
	}

	token = strings.TrimSpace(token)
	
	file, err := h.service.GetFileByToken(token)
	if err != nil {
		if err.Error() == "file expired" {
			errorResponse(w, "Link expired", http.StatusGone)
		} else {
			errorResponse(w, "File not found", http.StatusNotFound)
		}
		return
	}

	response := models.DownloadResponse{
		Success: true,
	}
	response.Data.Filename = file.OriginalName
	response.Data.Size = file.FileSize
	response.Data.MimeType = file.MimeType
	response.Data.ExpiresAt = file.ExpiryDate.Format(time.RFC3339)

	w.Header().Set("Content-Type", "application/json")
	jsonResponse(w, response)
}

func (h *SimpleFileHandler) Download(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	
	if token == "" {
		errorResponse(w, "token is required", http.StatusBadRequest)
		return
	}
	
	token = strings.TrimSpace(token)

	file, reader, err := h.service.DownloadFile(token)
	if err != nil {
		if err.Error() == "file expired" {
			errorResponse(w, "Link expired", http.StatusGone)
		} else {
			errorResponse(w, "File not found", http.StatusNotFound)
		}
		return
	}
	defer reader.Close()

	if r.Method == "OPTIONS" {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
		return
	}

	preview := r.URL.Query().Get("preview")
	
	if preview == "true" {
		w.Header().Set("Content-Disposition", `inline; filename="`+file.OriginalName+`"`)
		w.Header().Set("Content-Type", file.MimeType)
		w.Header().Set("Content-Length", strconv.FormatInt(file.FileSize, 10))
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Cache-Control", "public, max-age=3600")
	} else {
		w.Header().Set("Content-Disposition", `attachment; filename="`+file.OriginalName+`"`)
		w.Header().Set("Content-Type", file.MimeType)
		w.Header().Set("Content-Length", strconv.FormatInt(file.FileSize, 10))
		w.Header().Set("Cache-Control", "no-cache")
	}

	io.Copy(w, reader)
}

func (h *SimpleFileHandler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	jsonResponse(w, map[string]string{"status": "ok"})
}

