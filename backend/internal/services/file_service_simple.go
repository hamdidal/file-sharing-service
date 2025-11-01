package services

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"file-sharing-service/backend/internal/config"
	"file-sharing-service/backend/internal/models"
	"file-sharing-service/backend/internal/repository"
)

type SimpleFileService struct {
	repo   *repository.SimpleFileRepository
	config *config.Config
}

func NewSimpleFileService(repo *repository.SimpleFileRepository, cfg *config.Config) *SimpleFileService {
	return &SimpleFileService{repo: repo, config: cfg}
}

func (s *SimpleFileService) UploadFile(fileHeader *multipart.FileHeader) (*models.File, error) {
	// Validate file size
	if fileHeader.Size > s.config.MaxFileSize {
		return nil, fmt.Errorf("file size exceeds maximum allowed size of %d bytes", s.config.MaxFileSize)
	}

	// Validate file size is not zero
	if fileHeader.Size == 0 {
		return nil, fmt.Errorf("file size cannot be zero")
	}

	// Open uploaded file
	file, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Validate MIME type
	mimeType := fileHeader.Header.Get("Content-Type")
	if err := s.validateMimeType(mimeType, fileHeader.Filename); err != nil {
		return nil, err
	}

	// Magic number validation (first 512 bytes)
	magicBytes := make([]byte, 512)
	n, err := file.Read(magicBytes)
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	
	// Reset file pointer for copying
	if _, err := file.Seek(0, 0); err != nil {
		return nil, fmt.Errorf("failed to reset file pointer: %w", err)
	}

	// Basic magic number validation (detect some dangerous file types)
	if s.isDangerousFileType(magicBytes[:n], fileHeader.Filename) {
		return nil, fmt.Errorf("file type not allowed for security reasons")
	}

	// Generate unique IDs
	fileID := uuid.New().String()
	token := s.generateToken()
	
	// Create stored filename
	ext := filepath.Ext(fileHeader.Filename)
	storedName := token + ext
	uploadPath := filepath.Join(s.config.UploadPath, storedName)

	// Create upload directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(uploadPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}

	// Save file
	dst, err := os.Create(uploadPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		os.Remove(uploadPath) // Clean up on error
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	// Create file model
	now := time.Now()
	fileModel := &models.File{
		ID:            fileID,
		Token:         token,
		OriginalName:  fileHeader.Filename,
		StoredName:    storedName,
		FilePath:      uploadPath,
		FileSize:      fileHeader.Size,
		MimeType:      fileHeader.Header.Get("Content-Type"),
		UploadDate:    now,
		ExpiryDate:    now.Add(time.Duration(s.config.DefaultExpiryHours) * time.Hour),
		DownloadCount: 0,
		IsActive:      true,
	}

	// Save to database
	return s.repo.Create(fileModel)
}

func (s *SimpleFileService) GetFileByToken(token string) (*models.File, error) {
	file, err := s.repo.GetByToken(token)
	if err != nil {
		return nil, err
	}
	
	// Check if expired
	if file.ExpiryDate.Before(time.Now()) {
		return nil, fmt.Errorf("file expired")
	}
	
	return file, nil
}

func (s *SimpleFileService) DownloadFile(token string) (*models.File, io.ReadCloser, error) {
	file, err := s.repo.GetByToken(token)
	if err != nil {
		return nil, nil, err
	}

	// Open file for reading
	fileReader, err := os.Open(file.FilePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open file: %w", err)
	}

	// Increment download count asynchronously
	go func() {
		_ = s.repo.IncrementDownloadCount(token)
	}()

	return file, fileReader, nil
}

func (s *SimpleFileService) CleanupExpiredFiles() error {
	return s.repo.DeleteExpired()
}

func (s *SimpleFileService) generateToken() string {
	// Generate a longer, more secure token
	// Use UUID v4 and create a URL-safe token
	uuid := uuid.New().String()
	// Remove hyphens and take first 16 characters for better uniqueness
	token := strings.ReplaceAll(uuid, "-", "")[:16]
	return token
}

func (s *SimpleFileService) validateMimeType(mimeType string, filename string) error {
	// If all MIME types are allowed (*), skip validation
	if len(s.config.AllowedMimeTypes) == 1 && s.config.AllowedMimeTypes[0] == "*" {
		return nil
	}

	// Check extension blacklist
	ext := strings.ToLower(filepath.Ext(filename))
	dangerousExtensions := []string{".exe", ".bat", ".cmd", ".com", ".pif", ".scr", ".vbs", ".js", ".jar", ".sh"}
	for _, dangerousExt := range dangerousExtensions {
		if ext == dangerousExt {
			return fmt.Errorf("file extension not allowed: %s", ext)
		}
	}

	// If MIME type is empty or application/octet-stream, allow based on extension only
	if mimeType == "" || mimeType == "application/octet-stream" {
		// Allow common safe extensions
		safeExtensions := []string{".pdf", ".jpg", ".jpeg", ".png", ".gif", ".txt", ".doc", ".docx", ".xls", ".xlsx", ".zip", ".rar"}
		for _, safeExt := range safeExtensions {
			if ext == safeExt {
				return nil
			}
		}
	}

	// Validate against allowed MIME types
	for _, allowed := range s.config.AllowedMimeTypes {
		if allowed == "*" || allowed == mimeType || strings.HasPrefix(mimeType, allowed+"/") {
			return nil
		}
	}

	return fmt.Errorf("MIME type not allowed: %s", mimeType)
}

func (s *SimpleFileService) isDangerousFileType(magicBytes []byte, filename string) bool {
	// Check for executable files
	executableSignatures := [][]byte{
		{0x4D, 0x5A}, // MZ - Windows PE/EXE
		{0x7F, 0x45, 0x4C, 0x46}, // ELF - Linux executable
	}
	
	for _, sig := range executableSignatures {
		if len(magicBytes) >= len(sig) && bytes.Equal(magicBytes[:len(sig)], sig) {
			return true
		}
	}

	// Check extension for scripts
	ext := strings.ToLower(filepath.Ext(filename))
	scriptExtensions := []string{".php", ".jsp", ".asp", ".aspx", ".pl", ".py", ".rb"}
	for _, scriptExt := range scriptExtensions {
		if ext == scriptExt {
			// Allow only if explicitly allowed in config
			return false // Let MIME validation handle this
		}
	}

	return false
}

