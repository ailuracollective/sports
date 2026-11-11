import type { Logger, LogFields, LogLevel } from "./logger";

// Console backend for local development. Mirrors the terminal adapter: it
// writes to the browser console and never reports remotely.
export class ConsoleLogger implements Logger {
  private log(level: LogLevel, msg: string, fields?: LogFields): void {
    const fn =
      level === "debug"
        ? console.debug
        : level === "info"
          ? console.info
          : level === "warn"
            ? console.warn
            : console.error;
    if (fields && Object.keys(fields).length > 0) {
      fn(msg, fields);
    } else {
      fn(msg);
    }
  }

  debug(msg: string, fields?: LogFields): void {
    this.log("debug", msg, fields);
  }
  info(msg: string, fields?: LogFields): void {
    this.log("info", msg, fields);
  }
  warn(msg: string, fields?: LogFields): void {
    this.log("warn", msg, fields);
  }
  error(msg: string, fields?: LogFields): void {
    this.log("error", msg, fields);
  }
  fatal(msg: string, fields?: LogFields): void {
    this.log("fatal", msg, fields);
  }
  flush(): void {
    // Nothing to flush for the console backend.
  }
}
