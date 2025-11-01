import { ApiClient } from "../api/client";
import { DownloadInfoResponse } from "../types";
import { toastManager } from "../utils/toast";
import { formatFileSize } from "../utils/formatters";
import { CountdownTimer } from "../utils/countdown";
import { formatTimeRemaining } from "../utils/formatters";
import { ImagePreview } from "./ImagePreview";

export class DownloadPage {
  private container: HTMLElement;
  private apiClient: ApiClient;
  private countdownTimer: CountdownTimer | null = null;
  private imagePreview: ImagePreview | null = null;

  constructor(containerId: string) {
    this.container = document.getElementById(containerId)!;
    this.apiClient = new ApiClient();
  }

  async load(token: string): Promise<void> {
    if (!token || token.trim() === "") {
      this.showError("Invalid file link");
      return;
    }

    const cleanToken = token.trim();

    try {
      this.showLoading();
      const response = await this.apiClient.getDownloadInfo(cleanToken);
      // Ensure loading is hidden before showing file info
      this.container.innerHTML = "";
      this.showFileInfo(response, cleanToken);
    } catch (error) {
      let errorMessage = "File not found";
      if (error instanceof Error) {
        errorMessage = error.message;
      } else if (typeof error === "string") {
        errorMessage = error;
      }

      this.showError(errorMessage);
      toastManager.show(errorMessage, "error");
    }
  }

  private showLoading(): void {
    this.container.innerHTML = `
      <div class="download-page">
        <div class="download-wrapper">
          <div class="download-card">
            <div class="loading-spinner"></div>
            <p class="loading-text">Loading...</p>
          </div>
        </div>
      </div>
    `;
  }

  private showFileInfo(response: DownloadInfoResponse, token: string): void {
    this.countdownTimer = new CountdownTimer(
      response.data.expiresAt,
      (result) => {
        const timeEl = document.getElementById("file-countdown");
        if (timeEl) {
          if (result.expired) {
            timeEl.textContent = "Expired";
            timeEl.classList.add("expired");
            const downloadBtnEl = document.getElementById(
              "download-btn"
            ) as HTMLButtonElement | null;
            if (downloadBtnEl) {
              downloadBtnEl.disabled = true;
              downloadBtnEl.textContent = "Link Expired";
            }
          } else {
            timeEl.textContent = formatTimeRemaining(result);
            timeEl.classList.remove("expired");
          }
        }
      }
    );
    this.countdownTimer.start();

    const isPreviewable = this.isPreviewable(response.data.mimeType);
    const previewUrl = isPreviewable
      ? this.apiClient.getPreviewUrl(token)
      : null;

    this.container.innerHTML = `
      <div class="download-page">
        <div class="download-wrapper">
          ${
            isPreviewable && previewUrl
              ? `
            <div class="file-preview-container" id="preview-container">
              ${this.renderPreviewContent(previewUrl, response.data.mimeType)}
            </div>
          `
              : ""
          }
          <div class="download-card">
            <div class="download-info">
              <h2 class="download-file-name">${this.escapeHtml(response.data.filename)}</h2>
            </div>
            <div class="countdown">
              Link expires in <span class="countdown-time" id="file-countdown"></span>
            </div>
            <button class="download-button" id="download-btn">
              Download
            </button>
            <button class="back-to-upload-btn" id="back-to-upload-btn">
              <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
                <path stroke-linecap="round" stroke-linejoin="round" d="M10.5 19.5L3 12m0 0l7.5-7.5M3 12h18" />
              </svg>
              Upload New File
            </button>
          </div>
        </div>
      </div>
    `;

    const downloadBtn = document.getElementById(
      "download-btn"
    ) as HTMLButtonElement;
    if (downloadBtn) {
      downloadBtn.addEventListener("click", async () => {
        try {
          downloadBtn.disabled = true;
          downloadBtn.textContent = "Downloading...";
          await this.apiClient.downloadFile(token);
          toastManager.show("File downloaded successfully!", "success");
          downloadBtn.disabled = false;
          downloadBtn.textContent = "Download";
        } catch (error) {
          const errorMsg =
            error instanceof Error ? error.message : "Download error";
          toastManager.show(errorMsg, "error");
          downloadBtn.disabled = false;
          downloadBtn.textContent = "Download";
        }
      });
    }

    // Back to upload button
    const backToUploadBtn = document.getElementById("back-to-upload-btn");
    if (backToUploadBtn) {
      backToUploadBtn.addEventListener("click", () => {
        window.location.href = "/";
      });
    }

    if (isPreviewable && previewUrl) {
      if (response.data.mimeType.startsWith("image/")) {
        setTimeout(() => {
          const imageContainer = document.getElementById(
            "image-preview-container"
          );
          if (imageContainer) {
            this.imagePreview = new ImagePreview(
              "image-preview-container",
              previewUrl
            );
          }
        }, 0);
      } else {
        this.loadPreview(previewUrl, response.data.mimeType, token);
      }
    }
  }

  private renderPreviewContent(previewUrl: string, mimeType: string): string {
    if (mimeType.startsWith("image/")) {
      return `
        <div id="image-preview-container"></div>
      `;
    } else if (mimeType === "application/pdf") {
      return `
        <div class="pdf-preview">
          <iframe 
            src="${this.escapeHtml(previewUrl)}#toolbar=0&navpanes=0&scrollbar=0" 
            class="preview-iframe"
            id="preview-iframe"
            title="PDF Preview"
            allow="fullscreen"
          ></iframe>
        </div>
      `;
    }
    return "";
  }

  private loadPreview(
    previewUrl: string,
    mimeType: string,
    token: string
  ): void {
    const previewContainer = document.getElementById("preview-container");
    if (!previewContainer) return;

    if (mimeType === "application/pdf") {
      const iframe = document.getElementById(
        "preview-iframe"
      ) as HTMLIFrameElement | null;
      if (iframe) {
        iframe.onerror = () => {
          const container = iframe.parentElement;
          if (container) {
            container.innerHTML = `
              <div class="preview-error">
                <p>Failed to load PDF preview</p>
              </div>
            `;
          }
        };
      }
    }
  }

  private isPreviewable(mimeType: string): boolean {
    return mimeType.startsWith("image/") || mimeType === "application/pdf";
  }

  private escapeHtml(text: string): string {
    const div = document.createElement("div");
    div.textContent = text;
    return div.innerHTML;
  }

  private showError(message: string): void {
    this.container.innerHTML = `
      <div class="download-page">
        <div class="download-wrapper">
          <div class="download-card">
            <div class="error-icon">${message.includes("expired") ? "⏰" : "❌"}</div>
            <h2 class="error-title">${this.escapeHtml(message)}</h2>
            <p class="error-description">
              ${
                message.includes("expired")
                  ? "This file sharing link has expired."
                  : message.includes("not found")
                    ? "The file you are looking for could not be found or has been deleted."
                    : "An error occurred. Please try again."
              }
            </p>
            <a href="/" class="download-button">Back to Home</a>
          </div>
        </div>
      </div>
    `;

    if (this.countdownTimer) {
      this.countdownTimer.stop();
    }
  }

  destroy(): void {
    if (this.countdownTimer) {
      this.countdownTimer.stop();
    }
    if (this.imagePreview) {
      this.imagePreview.destroy();
      this.imagePreview = null;
    }
  }
}
