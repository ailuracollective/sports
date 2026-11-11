import { ConsoleLogger } from "./console";
import { SentryLogger } from "./sentry";
import type { Logger } from "./logger";

// Selects the backend from VITE_SENTRY_DSN, mirroring the api's
// LOG_ADAPTER selection. An empty DSN keeps the console backend.
const dsn = (import.meta.env.VITE_SENTRY_DSN as string | undefined)?.trim();

export const logger: Logger = dsn
  ? new SentryLogger(dsn, import.meta.env.MODE)
  : new ConsoleLogger();

export type { Logger, LogLevel, LogFields } from "./logger";
