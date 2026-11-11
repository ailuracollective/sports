import { apiRequest, toSession, type TokenAttributes } from "@/lib/api/client";
import { writeDocument, type Document } from "@/lib/api/jsonapi";
import { setSession, type Session } from "@/lib/api/session";
import type { UserAttributes } from "@/features/access/api";

export const auth = {
  async login(email: string, password: string): Promise<Session> {
    const document = await apiRequest<Document<TokenAttributes>>("/api/auth/login", {
      method: "POST",
      auth: false,
      body: writeDocument("sessions", { email, password }),
    });
    const session = toSession(document.data.attributes);
    setSession(session);
    return session;
  },

  async register(email: string, name: string, password: string): Promise<void> {
    await apiRequest<Document<UserAttributes>>("/api/auth/register", {
      method: "POST",
      auth: false,
      body: writeDocument("users", { email, name, password }),
    });
  },

  me: () => apiRequest<Document<UserAttributes>>("/api/auth/me"),

  async logout(): Promise<void> {
    await apiRequest<void>("/api/auth/logout", { method: "POST" });
    setSession(null);
  },

  forgotPassword: (email: string) =>
    apiRequest<void>("/api/auth/password/forgot", {
      method: "POST",
      auth: false,
      body: writeDocument("password-resets", { email }),
    }),

  resetPassword: (token: string, password: string) =>
    apiRequest<void>("/api/auth/password/reset", {
      method: "POST",
      auth: false,
      body: writeDocument("password-resets", { token, password }),
    }),

  changePassword: (currentPassword: string, newPassword: string) =>
    apiRequest<void>("/api/auth/password/change", {
      method: "POST",
      body: writeDocument("password-changes", {
        current_password: currentPassword,
        new_password: newPassword,
      }),
    }),
};
