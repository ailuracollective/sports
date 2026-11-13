/** Attributes returned by the API for a signed direct upload. */
export type MediaUploadAttributes = {
  url: string;
  method: string;
  headers?: Record<string, string>;
  expires_at: string;
};

/**
 * Sends the file straight to the private bucket. This is the one deliberate
 * non-API fetch: the API only signs the URL, it never proxies the bytes.
 */
export async function uploadToSignedURL(upload: MediaUploadAttributes, file: File) {
  const response = await fetch(upload.url, {
    method: upload.method,
    headers: upload.headers,
    body: file,
    credentials: "omit",
  });
  if (!response.ok) {
    throw new Error(`No se pudo subir la imagen al almacenamiento (${response.status}).`);
  }
}
