import type { Document, ErrorDocument, JsonApiError } from "./jsonapi";
import { getSession, setSession, type Session } from "./session";

export const apiBaseUrl =
  (import.meta.env.VITE_API_URL as string | undefined) ?? "http://localhost:8080";

export class ApiError extends Error {
  readonly status: number;
  readonly code: string | undefined;
  readonly errors: JsonApiError[];

  constructor(status: number, errors: JsonApiError[]) {
    super(errors[0]?.detail ?? errors[0]?.title ?? `La solicitud ha fallado con ${status}`);
    this.name = "ApiError";
    this.status = status;
    this.code = errors[0]?.code;
    this.errors = errors;
  }
}

export type TokenAttributes = {
  access_token: string;
  token_type: "Bearer";
  expires_in: number;
  expires_at: string;
  refresh_token: string;
  refresh_expires_in: number;
  refresh_expires_at: string;
};

export function toSession(attributes: TokenAttributes): Session {
  const now = Date.now();
  const expiresAt = Date.parse(attributes.expires_at);
  const refreshExpiresAt = Date.parse(attributes.refresh_expires_at);
  return {
    accessToken: attributes.access_token,
    refreshToken: attributes.refresh_token,
    expiresAt: Number.isNaN(expiresAt) ? now + attributes.expires_in * 1000 : expiresAt,
    refreshExpiresAt: Number.isNaN(refreshExpiresAt)
      ? now + attributes.refresh_expires_in * 1000
      : refreshExpiresAt,
  };
}

type Method = "GET" | "POST" | "PATCH" | "PUT" | "DELETE";

export type RequestOptions = {
  method?: Method;
  body?: unknown;
  /** Attach the bearer token and renew it once on 401. Defaults to true. */
  auth?: boolean;
  /** Send an Idempotency-Key header, required by some admin writes. */
  idempotencyKey?: boolean | string;
  /** HTTP statuses whose body is still useful, such as health's degraded 503. */
  acceptStatus?: number[];
};

async function send(
  path: string,
  options: RequestOptions,
  token: string | null,
): Promise<Response> {
  const headers: Record<string, string> = { Accept: "application/vnd.api+json" };
  if (options.body !== undefined) headers["Content-Type"] = "application/vnd.api+json";
  if (token) headers.Authorization = `Bearer ${token}`;
  if (typeof options.idempotencyKey === "string")
    headers["Idempotency-Key"] = options.idempotencyKey;
  else if (options.idempotencyKey) headers["Idempotency-Key"] = crypto.randomUUID();

  return fetch(`${apiBaseUrl}${path}`, {
    method: options.method ?? "GET",
    headers,
    body: options.body === undefined ? undefined : JSON.stringify(options.body),
  });
}

async function parseError(response: Response): Promise<ApiError> {
  let errors: JsonApiError[] = [
    { status: String(response.status), title: response.statusText || "La solicitud ha fallado" },
  ];
  try {
    const body = (await response.json()) as ErrorDocument;
    if (Array.isArray(body.errors) && body.errors.length > 0) errors = body.errors;
  } catch {
    // Not a JSON:API error document; keep the HTTP fallback.
  }
  return new ApiError(response.status, errors);
}

async function refreshSession(): Promise<Session | null> {
  const current = getSession();
  if (!current) return null;

  const response = await send(
    "/api/auth/refresh",
    {
      method: "POST",
      body: {
        data: { type: "sessions", attributes: { refresh_token: current.refreshToken } },
      },
    },
    null,
  );
  if (!response.ok) return null;

  const body = (await response.json()) as Document<TokenAttributes>;
  const next = toSession(body.data.attributes);
  setSession(next);
  return next;
}

let refreshInFlight: Promise<Session | null> | null = null;

/** Rotates the refresh token once, no matter how many requests hit a 401. */
export function renewSession(): Promise<Session | null> {
  refreshInFlight ??= refreshSession().finally(() => {
    refreshInFlight = null;
  });
  return refreshInFlight;
}

export async function apiRequest<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const authenticated = options.auth ?? true;
  const requestOptions =
    options.idempotencyKey === true ? { ...options, idempotencyKey: crypto.randomUUID() } : options;
  let token = authenticated ? (getSession()?.accessToken ?? null) : null;
  let response = await send(path, requestOptions, token);

  if (response.status === 401 && authenticated && getSession()) {
    const renewed = await renewSession();
    if (renewed) {
      token = renewed.accessToken;
      response = await send(path, requestOptions, token);
    } else {
      setSession(null);
    }
  }

  if (!response.ok && !options.acceptStatus?.includes(response.status)) {
    throw await parseError(response);
  }
  if (response.status === 204) return undefined as T;
  return (await response.json()) as T;
}
