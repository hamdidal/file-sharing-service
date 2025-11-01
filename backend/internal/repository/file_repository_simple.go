package repository

import (
	"database/sql"
	"fmt"
	"time"
	"file-sharing-service/backend/internal/models"
)

type SimpleFileRepository struct {
	db *SQLiteDB
}

func NewSimpleFileRepository(db *SQLiteDB) *SimpleFileRepository {
	return &SimpleFileRepository{db: db}
}

func (r *SimpleFileRepository) Create(file *models.File) (*models.File, error) {
	query := `INSERT INTO files (id, token, original_name, stored_name, file_path, file_size, mime_type, upload_date, expiry_date, download_count, is_active) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	
	_, err := r.db.DB.Exec(query, file.ID, file.Token, file.OriginalName, file.StoredName, file.FilePath, 
		file.FileSize, file.MimeType, file.UploadDate, file.ExpiryDate, file.DownloadCount, file.IsActive)
	
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	
	return file, nil
}

func (r *SimpleFileRepository) GetByToken(token string) (*models.File, error) {
	query := `SELECT id, token, original_name, stored_name, file_path, file_size, mime_type, upload_date, expiry_date, download_count, is_active 
	          FROM files WHERE token = ? AND is_active = 1`
	
	file := &models.File{}
	var uploadDate, expiryDate time.Time
	
	err := r.db.DB.QueryRow(query, token).Scan(&file.ID, &file.Token, &file.OriginalName, &file.StoredName, 
		&file.FilePath, &file.FileSize, &file.MimeType, &uploadDate, &expiryDate, &file.DownloadCount, &file.IsActive)
	
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("file not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get file: %w", err)
	}
	
	file.UploadDate = uploadDate
	file.ExpiryDate = expiryDate
	
	// Check if file is expired
	if file.ExpiryDate.Before(time.Now()) {
		return nil, fmt.Errorf("file expired")
	}
	
	return file, nil
}

func (r *SimpleFileRepository) IncrementDownloadCount(token string) error {
	query := `UPDATE files SET download_count = download_count + 1 WHERE token = ?`
	_, err := r.db.DB.Exec(query, token)
	return err
}

func (r *SimpleFileRepository) DeleteExpired() error {
	query := `UPDATE files SET is_active = 0 WHERE expiry_date < ? AND is_active = 1`
	_, err := r.db.DB.Exec(query, time.Now())
	return err
}

func (r *SimpleFileRepository) DeleteOldFiles() error {
	// Delete files older than 24 hours (to clean up storage)
	cutoff := time.Now().Add(-24 * time.Hour)
	query := `DELETE FROM files WHERE expiry_date < ?`
	_, err := r.db.DB.Exec(query, cutoff)
	return err
}

func (r *SimpleFileRepository) InitSchema() error {
	schema := `
	CREATE TABLE IF NOT EXISTS files (
		id TEXT PRIMARY KEY,
		token TEXT UNIQUE NOT NULL,
		original_name TEXT NOT NULL,
		stored_name TEXT NOT NULL,
		file_path TEXT NOT NULL,
		file_size INTEGER NOT NULL,
		mime_type TEXT,
		upload_date DATETIME DEFAULT CURRENT_TIMESTAMP,
		expiry_date DATETIME NOT NULL,
		download_count INTEGER DEFAULT 0,
		is_active INTEGER DEFAULT 1
	);
	
	CREATE INDEX IF NOT EXISTS idx_files_token ON files(token);
	CREATE INDEX IF NOT EXISTS idx_files_expiry_date ON files(expiry_date);
	CREATE INDEX IF NOT EXISTS idx_files_is_active ON files(is_active);
	`
	
	_, err := r.db.DB.Exec(schema)
	return err
}

