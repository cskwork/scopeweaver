/** Saves a file the browser already holds. */
export function saveBlob(blob: Blob, filename: string): void {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename;
  document.body.appendChild(link);
  link.click();
  link.remove();
  URL.revokeObjectURL(url);
}

/** Saves an export response under the name the server chose. */
export async function saveResponse(response: Response, fallbackName: string): Promise<void> {
  const blob = await response.blob();
  const disposition = response.headers.get("Content-Disposition") ?? "";
  saveBlob(blob, /filename="?([^"]+)"?/.exec(disposition)?.[1] ?? fallbackName);
}
