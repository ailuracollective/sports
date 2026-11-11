import { useSyncExternalStore } from "react";

export type Session = {
  accessToken: string;
  refreshToken: string;
  expiresAt: number;
  refreshExpiresAt: number;
};

const STORAGE_KEY = "sports.session";

const listeners = new Set<() => void>();
let cached: Session | null | undefined;

function isSession(value: unknown): value is Session {
  if (typeof value !== "object" || value === null) return false;
  const candidate = value as Record<string, unknown>;
  return (
    typeof candidate.accessToken === "string" &&
    typeof candidate.refreshToken === "string" &&
    typeof candidate.expiresAt === "number" &&
    typeof candidate.refreshExpiresAt === "number"
  );
}

function read(): Session | null {
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (!raw) return null;
    const parsed: unknown = JSON.parse(raw);
    return isSession(parsed) ? parsed : null;
  } catch {
    return null;
  }
}

/** A session whose refresh token has expired can no longer renew itself. */
function live(session: Session | null): Session | null {
  return session && session.refreshExpiresAt > Date.now() ? session : null;
}

export function getSession(): Session | null {
  if (cached === undefined) {
    cached = typeof window === "undefined" ? null : read();
  }
  return live(cached);
}

export function setSession(next: Session | null) {
  cached = next;
  if (typeof window !== "undefined") {
    if (next) window.localStorage.setItem(STORAGE_KEY, JSON.stringify(next));
    else window.localStorage.removeItem(STORAGE_KEY);
  }
  for (const listener of listeners) listener();
}

export function subscribeSession(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

/** Reads the session outside React state; the shell renders from it. */
export function useSession(): Session | null {
  return useSyncExternalStore(subscribeSession, getSession, () => null);
}

if (typeof window !== "undefined") {
  window.addEventListener("storage", (event) => {
    if (event.key !== STORAGE_KEY) return;
    cached = undefined;
    for (const listener of listeners) listener();
  });
}
