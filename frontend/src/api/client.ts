import {
  UploadResponse,
  DownloadInfoResponse,
  ApiError,
  UploadProgress,
} from "../types";

export class ApiClient {
  private baseURL: string;

  constructor(baseURL: string = "/api") {
    this.baseURL = baseURL;
  }

  async uploadFile(
    file: File,
    onProgress?: (progress: UploadProgress) => void
  ): Promise<UploadResponse> {
    const formData = new FormData();
    formData.append("file", file);

    return new Promise((resolve, reject) => {
      const xhr = new XMLHttpRequest();

      // Track upload progress
      if (onProgress) {
        xhr.upload.addEventListener("progress", (e) => {
          if (e.lengthComputable) {
            onProgress({
              loaded: e.loaded,
              total: e.total,
              percentage: Math.round((e.loaded / e.total) * 100),
            });
          }
        });
      }

      xhr.addEventListener("load", () => {
        if (xhr.status >= 200 && xhr.status < 300) {
          try {
            const response: UploadResponse = JSON.parse(xhr.responseText);
            resolve(response);
          } catch (error) {
            reject(new Error("Invalid response format"));
          }
        } else {
          try {
            const error: ApiError = JSON.parse(xhr.responseText);
            reject(new Error(error.error || "Upload failed"));
          } catch {
            reject(new Error(`Upload failed: ${xhr.statusText}`));
          }
        }
      });

      xhr.addEventListener("error", () => {
        reject(new Error("Network error"));
      });

      xhr.addEventListener("abort", () => {
        reject(new Error("Upload cancelled"));
      });

      xhr.open("POST", `${this.baseURL}/upload`);
      xhr.send(formData);
    });
  }

  async getDownloadInfo(token: string): Promise<DownloadInfoResponse> {
    const encodedToken = encodeURIComponent(token);
    const url = `${this.baseURL}/download/${encodedToken}`;

    try {
      const response = await fetch(url, {
        method: "GET",
        headers: {
          "Content-Type": "application/json",
        },
      });

      if (!response.ok) {
        if (response.status === 410) {
          throw new Error("Link expired");
        } else if (response.status === 404) {
          let errorMessage = "File not found";
          try {
            const errorData: ApiError = await response.json();
            errorMessage = errorData.error || errorMessage;
          } catch (e) {
            const errorText = await response.text();
            if (errorText) {
              errorMessage = errorText;
            }
          }
          throw new Error(errorMessage);
        }
        const error: ApiError = await response.json();
        throw new Error(
          error.error || `HTTP ${response.status}: Failed to get file info`
        );
      }

      const data = await response.json();
      return data;
    } catch (error) {
      throw error;
    }
  }

  async downloadFile(token: string): Promise<void> {
    const encodedToken = encodeURIComponent(token);
    const downloadUrl = `${this.baseURL}/file/${encodedToken}`;

    const response = await fetch(downloadUrl, {
      method: "GET",
    });

    if (!response.ok) {
      if (response.status === 410) {
        throw new Error("Link expired");
      } else if (response.status === 404) {
        throw new Error("File not found");
      }
      const errorText = await response.text();
      throw new Error(errorText || "Download error");
    }

    const blob = await response.blob();
    const contentDisposition = response.headers.get("Content-Disposition");
    let filename = "download";

    if (contentDisposition) {
      const filenameMatch =
        contentDisposition.match(/filename[*]?=['"]?([^'"]+)['"]?/i) ||
        contentDisposition.match(/filename=([^;]+)/i);
      if (filenameMatch && filenameMatch[1]) {
        filename = filenameMatch[1].trim();
        try {
          filename = decodeURIComponent(filename);
        } catch (e) {
          // Keep original if decode fails
        }
      }
    }

    const url = window.URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = filename;
    a.style.display = "none";
    document.body.appendChild(a);
    a.click();

    setTimeout(() => {
      window.URL.revokeObjectURL(url);
      document.body.removeChild(a);
    }, 100);
  }

  getPreviewUrl(token: string): string {
    const encodedToken = encodeURIComponent(token);
    return `${this.baseURL}/file/${encodedToken}?preview=true`;
  }
}
