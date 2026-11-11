/** A revision that still needs work before it is the active document. */
export function needsAttention(state?: string): boolean {
  return state === "draft" || state === "validated";
}
