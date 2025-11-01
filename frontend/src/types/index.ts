// API Response Types
export interface UploadResponse {
  success: boolean;
  data: {
    id: string;
    downloadUrl: string;
    expiresAt: string;
    filename: string;
    size: number;
  };
}

export interface DownloadInfoResponse {
  success: boolean;
  data: {
    filename: string;
    size: number;
    mimeType: string;
    expiresAt: string;
  };
}

export interface ApiError {
  error: string;
}

export interface UploadProgress {
  loaded: number;
  total: number;
  percentage: number;
}
