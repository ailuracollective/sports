/**
 * The field the glass sits on. Fixed, purely decorative and never interactive:
 * four soft colour fields under a light veil, so panels can frost them.
 */
export function Backdrop() {
  return (
    <div
      aria-hidden="true"
      className="bg-background pointer-events-none fixed inset-0 -z-10 overflow-hidden"
    >
      <div className="bg-brand/35 dark:bg-brand/40 absolute -top-[25%] -left-[20%] size-[70vmax] rounded-full blur-[120px]" />
      <div className="absolute top-[10%] -right-[25%] size-[65vmax] rounded-full bg-[#6f8dff]/35 blur-[140px] dark:bg-[#5b7cff]/35" />
      <div className="absolute -bottom-[30%] left-[10%] size-[60vmax] rounded-full bg-[#ffc27a]/45 blur-[140px] dark:bg-[#a86a2f]/40" />
      <div className="absolute -right-[15%] -bottom-[20%] size-[50vmax] rounded-full bg-[#c9a2ff]/30 blur-[140px] dark:bg-[#7b4bd1]/30" />
      <div className="absolute inset-0 bg-white/20 dark:bg-black/20" />
    </div>
  );
}
