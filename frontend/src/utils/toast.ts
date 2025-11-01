export type ToastType = "success" | "error" | "info";

export interface Toast {
  id: string;
  message: string;
  type: ToastType;
}

class ToastManager {
  private toasts: Toast[] = [];
  private container: HTMLElement | null = null;

  init(): void {
    this.container = document.createElement("div");
    this.container.id = "toast-container";
    this.container.className =
      "fixed top-4 right-4 z-50 space-y-2 pointer-events-none";
    document.body.appendChild(this.container);
  }

  show(
    message: string,
    type: ToastType = "info",
    duration: number = 3000
  ): void {
    if (!this.container) {
      this.init();
    }

    const toast: Toast = {
      id: Date.now().toString() + Math.random(),
      message,
      type,
    };

    this.toasts.push(toast);
    this.render();

    if (duration > 0) {
      setTimeout(() => {
        this.remove(toast.id);
      }, duration);
    }
  }

  remove(id: string): void {
    this.toasts = this.toasts.filter((t) => t.id !== id);
    this.render();
  }

  private render(): void {
    if (!this.container) return;

    this.container.innerHTML = "";

    this.toasts.forEach((toast) => {
      const toastEl = document.createElement("div");
      toastEl.className = `pointer-events-auto toast toast-${toast.type} animate-slide-in-right`;
      toastEl.innerHTML = `
        <div class="flex items-center gap-2 p-4 rounded-lg shadow-lg min-w-[300px] max-w-md">
          <span class="toast-icon">${this.getIcon(toast.type)}</span>
          <span class="flex-1">${toast.message}</span>
          <button class="toast-close" data-toast-id="${toast.id}">×</button>
        </div>
      `;

      const closeBtn = toastEl.querySelector(".toast-close");
      closeBtn?.addEventListener("click", () => this.remove(toast.id));

      this.container!.appendChild(toastEl);
    });
  }

  private getIcon(type: ToastType): string {
    switch (type) {
      case "success":
        return "✅";
      case "error":
        return "❌";
      case "info":
      default:
        return "ℹ️";
    }
  }
}

export const toastManager = new ToastManager();
