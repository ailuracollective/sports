import { toast } from "@/components/shadcn/toast";

/** Confirmation of a completed action, with the detail the user needs next. */
export function notifySuccess(title: string, description?: string) {
  toast.add({ title, description, type: "success" });
}

/** A recoverable failure. It stays longer and is announced urgently. */
export function notifyError(title: string, description?: string) {
  toast.add({ title, description, type: "error", priority: "high", timeout: 8000 });
}

export function notifyInfo(title: string, description?: string) {
  toast.add({ title, description, type: "info" });
}
