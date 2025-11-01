import { FileUploader } from "./components/FileUploader";
import { DownloadPage } from "./components/DownloadPage";
import { toastManager } from "./utils/toast";
import "./styles/main.css";

class App {
  private fileUploader: FileUploader | null = null;
  private downloadPage: DownloadPage | null = null;
  private currentView: "upload" | "download" = "upload";

  constructor() {
    this.init();
  }

  private init(): void {
    toastManager.init();

    const pathMatch = window.location.pathname.match(/^\/d\/([^\/?#]+)/);
    let pathToken = pathMatch ? pathMatch[1] : null;

    if (pathToken) {
      try {
        pathToken = decodeURIComponent(pathToken);
      } catch (e) {
        // Invalid token, ignore
      }
    }

    const urlParams = new URLSearchParams(window.location.search);
    let queryToken = urlParams.get("token");

    if (queryToken) {
      try {
        queryToken = decodeURIComponent(queryToken);
      } catch (e) {
        // Invalid token, ignore
      }
    }

    const downloadToken = pathToken || queryToken;

    if (downloadToken) {
      this.showDownloadPage(downloadToken);
    } else {
      this.showUploadPage();
    }

    window.addEventListener("popstate", () => {
      const pathMatch = window.location.pathname.match(/^\/d\/([^\/?#]+)/);
      let pathToken = pathMatch ? pathMatch[1] : null;

      if (pathToken) {
        try {
          pathToken = decodeURIComponent(pathToken);
        } catch (e) {
          // Invalid token, ignore
        }
      }

      const urlParams = new URLSearchParams(window.location.search);
      let queryToken = urlParams.get("token");

      if (queryToken) {
        try {
          queryToken = decodeURIComponent(queryToken);
        } catch (e) {
          // Invalid token, ignore
        }
      }

      const token = pathToken || queryToken;

      if (token) {
        this.showDownloadPage(token);
      } else {
        this.showUploadPage();
      }
    });
  }

  private showUploadPage(): void {
    this.currentView = "upload";

    if (this.downloadPage) {
      this.downloadPage.destroy();
      this.downloadPage = null;
    }

    const appContainer = document.getElementById("app")!;
    appContainer.innerHTML = `
      <div class="gradient-bg">
        <div class="orb orb-1"></div>
        <div class="orb orb-2"></div>
        <div class="orb orb-3"></div>
      </div>
      <div class="noise-overlay"></div>
      <div class="app-container">
        <header class="hero-container">
          <div class="hero-content">
            <h1 class="hero-title">
              <span class="text-reveal">Share</span>
              <span class="text-reveal gradient-text">Instantly</span>
            </h1>
            <p class="hero-subtitle">
              No signup. No limits. Just upload and share.
            </p>
          </div>
        </header>
        <main class="app-main">
          <div id="upload-container"></div>
        </main>
      </div>
    `;

    this.fileUploader = new FileUploader("upload-container");
  }

  private showDownloadPage(token: string): void {
    this.currentView = "download";

    if (this.fileUploader) {
      this.fileUploader = null;
    }

    const newUrl = `${window.location.origin}/d/${token}`;
    if (window.location.pathname !== `/d/${token}`) {
      window.history.pushState({ token }, "", newUrl);
    }

    const appContainer = document.getElementById("app")!;
    appContainer.innerHTML = `
      <div class="gradient-bg">
        <div class="orb orb-1"></div>
        <div class="orb orb-2"></div>
        <div class="orb orb-3"></div>
      </div>
      <div class="noise-overlay"></div>
      <div class="app-container">
        <header class="hero-container">
          <div class="hero-content">
            <h1 class="hero-title">
              <span class="text-reveal">Download</span>
              <span class="text-reveal gradient-text">File</span>
            </h1>
          </div>
        </header>
        <main class="app-main">
          <div id="download-container"></div>
        </main>
      </div>
    `;

    this.downloadPage = new DownloadPage("download-container");
    this.downloadPage.load(token);
  }
}

document.addEventListener("DOMContentLoaded", () => {
  new App();
});
