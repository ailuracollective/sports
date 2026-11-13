/** Attributes returned by the API for a signed direct upload. */
export type MediaUploadAttributes = {
  url: string;
  method: string;
  headers?: Record<string, string>;
  expires_at: string;
};

/** One stored file inside a record. */
export type MediaAttributes = {
  id: string;
  collection: string;
  url: string;
  file_name?: string;
  mime_type: string;
  size: number;
  width?: number;
  height?: number;
  updated_at: string;
};

/** Finds the file in a named collection (photo, crest, ...). */
export function mediaOf(media: MediaAttributes[] | undefined, collection: string) {
  return media?.find((item) => item.collection === collection);
}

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
