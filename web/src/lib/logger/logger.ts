// Provider-neutral application logger contract for the web app.
//
// Business code depends on Logger, never on a concrete backend. The console
// implementation is the default for local development; the Sentry implementation
// reports to GlitchTip/Sentry when VITE_SENTRY_DSN is set. A Logger performs
// one log call at a time; buffering, sampling and routing are out of scope.
export type LogLevel = "debug" | "info" | "warn" | "error" | "fatal";

export type LogFields = Record<string, unknown>;

export interface Logger {
  debug(msg: string, fields?: LogFields): void;
  info(msg: string, fields?: LogFields): void;
  warn(msg: string, fields?: LogFields): void;
  error(msg: string, fields?: LogFields): void;
  fatal(msg: string, fields?: LogFields): void;
  flush(timeoutMs?: number): void;
}
