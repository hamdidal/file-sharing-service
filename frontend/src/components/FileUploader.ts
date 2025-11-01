import { ApiClient } from "../api/client";
import { UploadResponse, UploadProgress } from "../types";
import { toastManager } from "../utils/toast";
import { generateQRCodeAdvanced } from "../utils/qrcode";
import { formatFileSize } from "../utils/formatters";
import { CountdownTimer } from "../utils/countdown";
import { formatTimeRemaining } from "../utils/formatters";

export class FileUploader {
  private container: HTMLElement;
  private apiClient: ApiClient;
  private fileInput!: HTMLInputElement;
  private dropZone!: HTMLElement;
  private uploadArea!: HTMLElement;

  constructor(containerId: string) {
    this.container = document.getElementById(containerId)!;
    this.apiClient = new ApiClient();
    this.render();
    this.setupEventListeners();
  }

  private render(): void {
    this.container.innerHTML = `
      <div class="upload-wrapper">
        <div class="upload-zone" id="upload-zone">
          <div class="upload-zone-content" id="upload-content">
            <div class="upload-text">
              <h3>Drag your files here</h3>
              <p>or</p>
            </div>
            <button class="browse-btn" id="file-select-btn">
              Select File
            </button>
            <div class="file-info">
              <svg width="20" height="20" viewBox="0 0 20 20" fill="none">
                <path d="M10 0L12.5 5H17.5L14 8L16.5 13L10 10L3.5 13L6 8L2.5 5H7.5L10 0Z" fill="currentColor" opacity="0.5"/>
              </svg>
              <span>PDF, PNG, JPG, ZIP • Max 100MB</span>
            </div>
            <input type="file" id="file-input" style="display: none;" />
          </div>
        </div>
      </div>
      <div id="upload-result" class="upload-result" style="display: none;"></div>
    `;

    this.fileInput = document.getElementById("file-input") as HTMLInputElement;
    this.dropZone = document.getElementById("upload-zone")!;
    this.uploadArea = document.getElementById("upload-content")!;
  }

  private setupEventListeners(): void {
    const fileSelectBtn = document.getElementById("file-select-btn")!;
    fileSelectBtn.addEventListener("click", () => {
      this.fileInput.click();
    });

    this.fileInput.addEventListener("change", (e) => {
      const files = (e.target as HTMLInputElement).files;
      if (files && files.length > 0) {
        this.handleFile(files[0]);
      }
    });

    // Drag and drop
    this.dropZone.addEventListener("dragover", (e) => {
      e.preventDefault();
      e.stopPropagation();
      this.dropZone.classList.add("dragover");
    });

    this.dropZone.addEventListener("dragleave", (e) => {
      e.preventDefault();
      e.stopPropagation();
      this.dropZone.classList.remove("dragover");
    });

    this.dropZone.addEventListener("drop", (e) => {
      e.preventDefault();
      e.stopPropagation();
      this.dropZone.classList.remove("dragover");

      const files = e.dataTransfer?.files;
      if (files && files.length > 0) {
        this.handleFile(files[0]);
      }
    });
  }

  private async handleFile(file: File): Promise<void> {
    const maxSize = 100 * 1024 * 1024;
    if (file.size > maxSize) {
      toastManager.show(`File size cannot exceed 100MB`, "error");
      return;
    }

    this.showProgress(file);

    try {
      const response = await this.apiClient.uploadFile(file, (progress) => {
        this.updateProgress(progress.percentage);
      });

      this.showSuccess(response);
      toastManager.show("File uploaded successfully!", "success");
    } catch (error) {
      this.showError(error instanceof Error ? error.message : "Upload error");
      toastManager.show(
        error instanceof Error ? error.message : "Upload error",
        "error"
      );
    }
  }

  private showProgress(file: File): void {
    this.uploadArea.innerHTML = `
      <div class="progress-card">
        <div class="progress-header">
          <div class="file-details">
            <div class="file-icon-small">📄</div>
            <div>
              <div class="file-name">${file.name}</div>
              <div class="file-size">${formatFileSize(file.size)}</div>
            </div>
          </div>
        </div>
        <div class="progress-track">
          <div class="progress-fill" id="progress-fill" style="width: 0%"></div>
        </div>
        <div class="progress-status">
          <span>Uploading...</span>
          <span class="progress-percent" id="progress-text">0%</span>
        </div>
        <button class="cancel-btn" id="cancel-upload">Cancel</button>
      </div>
    `;

    const cancelBtn = document.getElementById("cancel-upload");
    if (cancelBtn) {
      cancelBtn.addEventListener("click", () => {
        // Upload cancellation would need to be handled via AbortController
        // For now, just reset the UI
        this.render();
      });
    }
  }

  private updateProgress(percentage: number): void {
    const progressFill = document.getElementById("progress-fill");
    const progressText = document.getElementById("progress-text");

    if (progressFill) {
      progressFill.style.width = `${percentage}%`;
    }
    if (progressText) {
      progressText.textContent = `${percentage}%`;
    }
  }

  private async showSuccess(response: UploadResponse): Promise<void> {
    const resultContainer = document.getElementById("upload-result")!;
    resultContainer.style.display = "block";

    // Generate QR code
    const qrCodeDataUrl = await generateQRCodeAdvanced(
      response.data.downloadUrl,
      200
    );

    // Start countdown timer
    const countdownTimer = new CountdownTimer(
      response.data.expiresAt,
      (result) => {
        const timeEl = document.getElementById("countdown-time");
        if (timeEl) {
          if (result.expired) {
            timeEl.textContent = "Expired";
            timeEl.classList.add("expired");
          } else {
            timeEl.textContent = formatTimeRemaining(result);
            timeEl.classList.remove("expired");
          }
        }
      }
    );
    countdownTimer.start();

    resultContainer.innerHTML = `
      <div class="success-container">
        <div class="success-icon">
          <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75 11.25 15 15 9.75M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z" />
          </svg>
        </div>
        <h3 class="success-title">File uploaded successfully!</h3>
        <div class="success-content">
          <div class="success-info">
            <p class="file-name-display">${response.data.filename}</p>
          </div>
          <div class="link-container">
            <div class="link-box">
              <input 
                type="text" 
                class="link-text" 
                id="download-link" 
                value="${response.data.downloadUrl}" 
                readonly
              />
              <button class="copy-btn" id="copy-link-btn">
                <svg class="copy-icon" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="2" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 17.25v3.375c0 .621-.504 1.125-1.125 1.125h-9.75a1.125 1.125 0 0 1-1.125-1.125V7.875c0-.621.504-1.125 1.125-1.125H6.75a9 9 0 0 1 9 9Z" />
                  <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 7.5h3.375c.621 0 1.125.504 1.125 1.125v9.75a1.125 1.125 0 0 1-1.125 1.125h-9.75A1.125 1.125 0 0 1 9 18.375v-3.375" />
                </svg>
                <span class="copy-text">Copy</span>
              </button>
            </div>
          </div>
          <div class="qr-container">
            <img src="${qrCodeDataUrl}" alt="QR Code" class="qr-code" />
          </div>
          <div class="countdown">
            Link expires in <span class="countdown-time" id="countdown-time"></span>
          </div>
          <button class="browse-btn" id="new-upload-btn">
            Upload New File
          </button>
        </div>
      </div>
    `;

    // Copy link functionality
    const copyBtn = document.getElementById("copy-link-btn");
    const downloadLinkInput = document.getElementById(
      "download-link"
    ) as HTMLInputElement;

    if (copyBtn && downloadLinkInput) {
      copyBtn.addEventListener("click", async () => {
        try {
          await navigator.clipboard.writeText(response.data.downloadUrl);
          toastManager.show("Link copied!", "success");

          const copyText = copyBtn.querySelector(".copy-text");
          const copyIcon = copyBtn.querySelector(".copy-icon");
          if (copyText) {
            copyText.textContent = "Copied";
          }
          if (copyIcon) {
            copyIcon.innerHTML = `<path stroke-linecap="round" stroke-linejoin="round" d="M4.5 12.75l6 6 9-13.5" />`;
          }
          copyBtn.classList.add("copied");

          setTimeout(() => {
            if (copyText) {
              copyText.textContent = "Copy";
            }
            if (copyIcon) {
              copyIcon.innerHTML = `
                <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 17.25v3.375c0 .621-.504 1.125-1.125 1.125h-9.75a1.125 1.125 0 0 1-1.125-1.125V7.875c0-.621.504-1.125 1.125-1.125H6.75a9 9 0 0 1 9 9Z" />
                <path stroke-linecap="round" stroke-linejoin="round" d="M15.75 7.5h3.375c.621 0 1.125.504 1.125 1.125v9.75a1.125 1.125 0 0 1-1.125 1.125h-9.75A1.125 1.125 0 0 1 9 18.375v-3.375" />
              `;
            }
            copyBtn.classList.remove("copied");
          }, 2000);
        } catch (error) {
          downloadLinkInput.select();
          toastManager.show("Text selected - press Ctrl+C to copy", "info");
        }
      });
    }

    // New upload button
    const newUploadBtn = document.getElementById("new-upload-btn");
    if (newUploadBtn) {
      newUploadBtn.addEventListener("click", () => {
        resultContainer.style.display = "none";
        countdownTimer.stop();
        this.render();
      });
    }

    // Hide upload zone
    this.dropZone.style.display = "none";
  }

  private showError(message: string): void {
    this.uploadArea.innerHTML = `
      <div class="upload-error">
        <span class="error-icon">❌</span>
        <p class="error-message">${message}</p>
        <button class="btn btn-primary" id="retry-btn">Try Again</button>
      </div>
    `;

    const retryBtn = document.getElementById("retry-btn");
    if (retryBtn) {
      retryBtn.addEventListener("click", () => {
        this.render();
      });
    }
  }
}
