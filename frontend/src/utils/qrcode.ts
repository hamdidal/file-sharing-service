// Simple QR Code generator using canvas (for basic implementation)
// In production, consider using a proper QR library

export function generateQRCode(text: string, size: number = 200): string {
  // Create canvas element
  const canvas = document.createElement("canvas");
  const ctx = canvas.getContext("2d");
  if (!ctx) {
    throw new Error("Canvas context not available");
  }

  canvas.width = size;
  canvas.height = size;

  // Simple QR-like pattern (for demo purposes)
  // In production, use a proper QR library
  const moduleSize = size / 25;
  ctx.fillStyle = "#000000";

  // Draw border
  ctx.fillRect(0, 0, size, size);
  ctx.fillStyle = "#FFFFFF";
  ctx.fillRect(
    moduleSize,
    moduleSize,
    size - moduleSize * 2,
    size - moduleSize * 2
  );

  // Draw pattern based on text hash
  let hash = 0;
  for (let i = 0; i < text.length; i++) {
    hash = text.charCodeAt(i) + ((hash << 5) - hash);
  }

  ctx.fillStyle = "#000000";
  for (let x = 0; x < 25; x++) {
    for (let y = 0; y < 25; y++) {
      const value = (hash + x * y) % 3;
      if (value === 0 || x === 0 || x === 24 || y === 0 || y === 24) {
        ctx.fillRect(
          moduleSize * x + moduleSize * 0.2,
          moduleSize * y + moduleSize * 0.2,
          moduleSize * 0.6,
          moduleSize * 0.6
        );
      }
    }
  }

  return canvas.toDataURL("image/png");
}

// Alternative: Use qrcode library if available
export async function generateQRCodeAdvanced(
  text: string,
  size: number = 200
): Promise<string> {
  try {
    // Try to use qrcode-generator library
    const qrcode = await import("qrcode-generator");
    const QRCode =
      typeof qrcode.default === "function"
        ? qrcode.default
        : qrcode.default || qrcode;

    // Initialize QR code (type number, error correction level)
    const qr = QRCode(0, "M");
    qr.addData(text);
    qr.make();

    const canvas = document.createElement("canvas");
    const ctx = canvas.getContext("2d");
    if (!ctx) {
      throw new Error("Canvas context not available");
    }

    canvas.width = size;
    canvas.height = size;

    const moduleCount = qr.getModuleCount();
    const moduleSize = size / moduleCount;

    ctx.fillStyle = "#FFFFFF";
    ctx.fillRect(0, 0, size, size);

    ctx.fillStyle = "#000000";
    for (let row = 0; row < moduleCount; row++) {
      for (let col = 0; col < moduleCount; col++) {
        if (qr.isDark(row, col)) {
          ctx.fillRect(
            col * moduleSize,
            row * moduleSize,
            moduleSize,
            moduleSize
          );
        }
      }
    }

    return canvas.toDataURL("image/png");
  } catch (error) {
    return generateQRCode(text, size);
  }
}
