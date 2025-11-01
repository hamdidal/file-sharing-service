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
	if fileHeader.Size > s.config.MaxFileSize {
		return nil, fmt.Errorf("file size exceeds maximum allowed size of %d bytes", s.config.MaxFileSize)
	}

	if fileHeader.Size == 0 {
		return nil, fmt.Errorf("file size cannot be zero")
	}

	file, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	mimeType := fileHeader.Header.Get("Content-Type")
	if err := s.validateMimeType(mimeType, fileHeader.Filename); err != nil {
		return nil, err
	}

	magicBytes := make([]byte, 512)
	n, err := file.Read(magicBytes)
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	
	if _, err := file.Seek(0, 0); err != nil {
		return nil, fmt.Errorf("failed to reset file pointer: %w", err)
	}

	if s.isDangerousFileType(magicBytes[:n], fileHeader.Filename) {
		return nil, fmt.Errorf("file type not allowed for security reasons")
	}

	fileID := uuid.New().String()
	token := s.generateToken()
	
	ext := filepath.Ext(fileHeader.Filename)
	storedName := token + ext
	uploadPath := filepath.Join(s.config.UploadPath, storedName)

	if err := os.MkdirAll(filepath.Dir(uploadPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}

	dst, err := os.Create(uploadPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		os.Remove(uploadPath)
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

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

	return s.repo.Create(fileModel)
}

func (s *SimpleFileService) GetFileByToken(token string) (*models.File, error) {
	file, err := s.repo.GetByToken(token)
	if err != nil {
		return nil, err
	}
	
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

	fileReader, err := os.Open(file.FilePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to open file: %w", err)
	}

	go func() {
		_ = s.repo.IncrementDownloadCount(token)
	}()

	return file, fileReader, nil
}

func (s *SimpleFileService) CleanupExpiredFiles() error {
	return s.repo.DeleteExpired()
}

func (s *SimpleFileService) generateToken() string {
	uuid := uuid.New().String()
	token := strings.ReplaceAll(uuid, "-", "")[:16]
	return token
}

func (s *SimpleFileService) validateMimeType(mimeType string, filename string) error {
	if len(s.config.AllowedMimeTypes) == 1 && s.config.AllowedMimeTypes[0] == "*" {
		return nil
	}

	ext := strings.ToLower(filepath.Ext(filename))
	dangerousExtensions := []string{".exe", ".bat", ".cmd", ".com", ".pif", ".scr", ".vbs", ".js", ".jar", ".sh"}
	for _, dangerousExt := range dangerousExtensions {
		if ext == dangerousExt {
			return fmt.Errorf("file extension not allowed: %s", ext)
		}
	}

	if mimeType == "" || mimeType == "application/octet-stream" {
		safeExtensions := []string{".pdf", ".jpg", ".jpeg", ".png", ".gif", ".txt", ".doc", ".docx", ".xls", ".xlsx", ".zip", ".rar"}
		for _, safeExt := range safeExtensions {
			if ext == safeExt {
				return nil
			}
		}
	}

	for _, allowed := range s.config.AllowedMimeTypes {
		if allowed == "*" || allowed == mimeType || strings.HasPrefix(mimeType, allowed+"/") {
			return nil
		}
	}

	return fmt.Errorf("MIME type not allowed: %s", mimeType)
}

func (s *SimpleFileService) isDangerousFileType(magicBytes []byte, filename string) bool {
	executableSignatures := [][]byte{
		{0x4D, 0x5A},
		{0x7F, 0x45, 0x4C, 0x46},
	}
	
	for _, sig := range executableSignatures {
		if len(magicBytes) >= len(sig) && bytes.Equal(magicBytes[:len(sig)], sig) {
			return true
		}
	}

	ext := strings.ToLower(filepath.Ext(filename))
	scriptExtensions := []string{".php", ".jsp", ".asp", ".aspx", ".pl", ".py", ".rb"}
	for _, scriptExt := range scriptExtensions {
		if ext == scriptExt {
			return false
		}
	}

	return false
}

