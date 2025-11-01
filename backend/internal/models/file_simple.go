package models

import "time"

// File represents a temporary file in the system
type File struct {
	ID            string    `json:"id" db:"id"`
	Token         string    `json:"token" db:"token"`
	OriginalName  string    `json:"original_name" db:"original_name"`
	StoredName    string    `json:"stored_name" db:"stored_name"`
	FilePath      string    `json:"file_path" db:"file_path"`
	FileSize      int64     `json:"file_size" db:"file_size"`
	MimeType      string    `json:"mime_type" db:"mime_type"`
	UploadDate    time.Time `json:"upload_date" db:"upload_date"`
	ExpiryDate    time.Time `json:"expiry_date" db:"expiry_date"`
	DownloadCount int       `json:"download_count" db:"download_count"`
	IsActive      bool      `json:"is_active" db:"is_active"`
}

// FileInfo is the public file information returned to clients
type FileInfo struct {
	ID            string    `json:"id"`
	Token         string    `json:"token"`
	OriginalName  string    `json:"filename"`
	FileSize      int64     `json:"size"`
	MimeType      string    `json:"mimeType"`
	UploadDate    time.Time `json:"uploadDate"`
	ExpiryDate    time.Time `json:"expiresAt"`
	DownloadCount int       `json:"downloadCount"`
	ExpiresIn     string    `json:"expiresIn,omitempty"`
}

// UploadResponse represents the response after successful file upload (prompt format)
type UploadResponse struct {
	Success bool `json:"success"`
	Data    struct {
		ID          string `json:"id"`
		DownloadURL string `json:"downloadUrl"`
		ExpiresAt   string `json:"expiresAt"`
		Filename    string `json:"filename"`
		Size        int64  `json:"size"`
	} `json:"data"`
}

// DownloadResponse represents file info response for download endpoint
type DownloadResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Filename  string `json:"filename"`
		Size      int64  `json:"size"`
		MimeType  string `json:"mimeType"`
		ExpiresAt string `json:"expiresAt"`
	} `json:"data"`
}

