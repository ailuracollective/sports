import * as Sentry from "@sentry/react";

import type { Logger, LogFields } from "./logger";

// Sentry backend for production. It is the only module in the logger family
// that imports @sentry/react, mirroring the api's logger/sentry package.
export class SentryLogger implements Logger {
  constructor(dsn: string, environment?: string) {
    Sentry.init({
      dsn,
      environment: environment ?? import.meta.env.MODE,
      tracesSampleRate: 0,
    });
  }

  private capture(
    level: "debug" | "info" | "warn" | "error" | "fatal",
    msg: string,
    fields?: LogFields,
  ): void {
    const sentryLevel = level === "warn" ? "warning" : level === "fatal" ? "fatal" : level;
    Sentry.withScope((scope) => {
      scope.setLevel(sentryLevel as never);
      if (fields && Object.keys(fields).length > 0) {
        scope.setContext("fields", fields as Record<string, unknown>);
      }
      Sentry.captureMessage(msg);
    });
  }

  debug(msg: string, fields?: LogFields): void {
    this.capture("debug", msg, fields);
  }
  info(msg: string, fields?: LogFields): void {
    this.capture("info", msg, fields);
  }
  warn(msg: string, fields?: LogFields): void {
    this.capture("warn", msg, fields);
  }
  error(msg: string, fields?: LogFields): void {
    this.capture("error", msg, fields);
  }
  fatal(msg: string, fields?: LogFields): void {
    this.capture("fatal", msg, fields);
  }
  flush(timeoutMs = 2000): void {
    void Sentry.flush(timeoutMs);
  }
}
