import { afterEach, describe, expect, it, vi } from "vite-plus/test";

import { ApiError, apiRequest, toSession } from "./client";
import { getSession, setSession } from "./session";

function json(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { "Content-Type": "application/vnd.api+json" },
  });
}

const refreshDocument = {
  data: {
    type: "tokens",
    id: "token-1",
    attributes: {
      access_token: "new-access",
      token_type: "Bearer" as const,
      expires_in: 60,
      expires_at: "2026-01-01T00:00:00Z",
      refresh_token: "new-refresh",
      refresh_expires_in: 120,
      refresh_expires_at: "2026-01-02T00:00:00Z",
    },
  },
};

function headersOf(init: RequestInit | undefined) {
  return (init?.headers ?? {}) as Record<string, string>;
}

afterEach(() => {
  vi.unstubAllGlobals();
  setSession(null);
});

describe("toSession", () => {
  it("turns token attributes into expiries", () => {
    const session = toSession(refreshDocument.data.attributes);
    expect(session.accessToken).toBe("new-access");
    expect(session.refreshToken).toBe("new-refresh");
    expect(session.expiresAt).toBeGreaterThan(Date.now());
    expect(session.refreshExpiresAt).toBeGreaterThan(session.expiresAt);
  });
});

describe("apiRequest", () => {
  it("renews the access token once on a 401 and retries", async () => {
    setSession({
      accessToken: "old-access",
      refreshToken: "old-refresh",
      expiresAt: Date.now() + 1000,
      refreshExpiresAt: Date.now() + 1000,
    });

    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(
        json({ errors: [{ status: "401", title: "Unauthorized", code: "token_expired" }] }, 401),
      )
      .mockResolvedValueOnce(json(refreshDocument))
      .mockResolvedValueOnce(
        json({ data: { type: "health", id: "status", attributes: { status: "ok" } } }),
      );
    vi.stubGlobal("fetch", fetchMock);

    const document = await apiRequest<{ data: { attributes: { status: string } } }>("/api/health");

    expect(document.data.attributes.status).toBe("ok");
    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(headersOf(fetchMock.mock.calls[0]?.[1]).Authorization).toBe("Bearer old-access");
    expect(headersOf(fetchMock.mock.calls[2]?.[1]).Authorization).toBe("Bearer new-access");
    expect(getSession()?.refreshToken).toBe("new-refresh");
  });

  it("maps a JSON:API error document to ApiError", async () => {
    setSession(null);
    vi.stubGlobal(
      "fetch",
      vi
        .fn()
        .mockResolvedValue(
          json(
            { errors: [{ status: "403", title: "Forbidden", detail: "Nope", code: "forbidden" }] },
            403,
          ),
        ),
    );

    const error = await apiRequest("/api/admin/users").catch((reason: unknown) => reason);

    expect(error).toBeInstanceOf(ApiError);
    expect((error as ApiError).status).toBe(403);
    expect((error as ApiError).code).toBe("forbidden");
    expect((error as ApiError).message).toBe("Nope");
  });
});
