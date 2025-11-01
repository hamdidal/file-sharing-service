-- Temporary file sharing schema for SQLite
-- Files expire after 2 hours by default

-- Create files table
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

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_files_token ON files(token);
CREATE INDEX IF NOT EXISTS idx_files_expiry_date ON files(expiry_date);
CREATE INDEX IF NOT EXISTS idx_files_is_active ON files(is_active);

