import { useSyncExternalStore } from "react";

export type Theme = "light" | "dark";

// The theme survives reloads in localStorage; without a stored value the
// system preference decides, so a first visit matches the OS.
const STORAGE_KEY = "sports.theme";
const listeners = new Set<() => void>();

export function pickTheme(stored: string | null, prefersDark: boolean): Theme {
  if (stored === "light" || stored === "dark") return stored;
  return prefersDark ? "dark" : "light";
}

function prefersDark(): boolean {
  return window.matchMedia("(prefers-color-scheme: dark)").matches;
}

export function resolveTheme(): Theme {
  return pickTheme(window.localStorage.getItem(STORAGE_KEY), prefersDark());
}

export function applyTheme(theme: Theme) {
  document.documentElement.classList.toggle("dark", theme === "dark");
  document.documentElement.style.colorScheme = theme;
}

export function setTheme(theme: Theme) {
  window.localStorage.setItem(STORAGE_KEY, theme);
  applyTheme(theme);
  for (const listener of listeners) listener();
}

function subscribe(listener: () => void) {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

// The server snapshot is light, so hydration starts on the light icon and
// settles after the inline script's class is read.
export function useTheme(): Theme {
  return useSyncExternalStore(subscribe, resolveTheme, () => "light");
}
