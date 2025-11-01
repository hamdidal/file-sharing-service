export class ImagePreview {
  private container: HTMLElement;
  private imageUrl: string;
  private imageElement: HTMLImageElement | null = null;

  constructor(containerId: string, imageUrl: string) {
    this.container = document.getElementById(containerId)!;
    this.imageUrl = imageUrl;
    this.render();
    this.loadImage();
  }

  private render(): void {
    this.container.innerHTML = `
      <div class="image-preview-wrapper">
        <div class="image-preview-container">
          <div class="image-loader">
            <div class="loader-spinner"></div>
            <p class="loader-text">Loading image...</p>
          </div>
          <img 
            class="preview-image-responsive"
            id="preview-image"
            alt="Image preview"
            style="display: none;"
            loading="lazy"
            crossorigin="anonymous"
          />
          <div class="image-error" id="image-error" style="display: none;">
            <div class="error-icon">⚠️</div>
            <p class="error-text">Failed to load image</p>
          </div>
        </div>
      </div>
    `;
  }

  private loadImage(): void {
    const img = this.container.querySelector(
      "#preview-image"
    ) as HTMLImageElement;
    const loader = this.container.querySelector(".image-loader") as HTMLElement;
    const errorDiv = this.container.querySelector(
      "#image-error"
    ) as HTMLElement;

    if (!img || !loader || !errorDiv) return;

    img.onload = () => {
      loader.style.display = "none";
      errorDiv.style.display = "none";
      img.style.display = "block";

      img.style.opacity = "0";
      img.style.transition = "opacity 0.3s ease-in";
      setTimeout(() => {
        img.style.opacity = "1";
      }, 10);
    };

    img.onerror = () => {
      loader.style.display = "none";
      img.style.display = "none";
      errorDiv.style.display = "flex";
    };

    img.src = this.imageUrl;
    this.imageElement = img;
  }

  destroy(): void {
    if (this.imageElement) {
      this.imageElement.onload = null;
      this.imageElement.onerror = null;
      this.imageElement.src = "";
    }
  }
}
