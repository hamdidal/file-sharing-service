export function formatFileSize(bytes: number): string {
  if (bytes === 0) return "0 Bytes";
  const k = 1024;
  const sizes = ["Bytes", "KB", "MB", "GB"];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return Math.round((bytes / Math.pow(k, i)) * 100) / 100 + " " + sizes[i];
}

export function formatTimeRemaining(result: {
  hours: number;
  minutes: number;
  seconds: number;
}): string {
  const parts: string[] = [];
  if (result.hours > 0) {
    parts.push(`${result.hours}h`);
  }
  if (result.minutes > 0) {
    parts.push(`${result.minutes}m`);
  }
  if (result.seconds > 0 || parts.length === 0) {
    parts.push(`${result.seconds}s`);
  }
  return parts.join(" ");
}

export function getFileIcon(mimeType: string): string {
  if (mimeType.startsWith("image/")) return "🖼️";
  if (mimeType.startsWith("video/")) return "🎥";
  if (mimeType.includes("pdf")) return "📄";
  if (mimeType.includes("text")) return "📝";
  if (
    mimeType.includes("zip") ||
    mimeType.includes("rar") ||
    mimeType.includes("tar")
  )
    return "📦";
  if (mimeType.includes("audio")) return "🎵";
  return "📎";
}
