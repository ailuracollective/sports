# Dark mode

## Specs

- **S1** — From the request: "añade darkmode usa el localstorage para persistir
  entre recargas".
- **S2** — Acceptance: the whole app can switch between light and dark; the
  choice survives a reload; the first visit follows the system preference; no
  light flash before the theme applies.
- **S3** — Constraints: the dark tokens already exist in `styles.css` (`.dark`),
  so no component gets a hard-coded colour. Follow `web/AGENTS.md` and
  `DESIGN.md`; icon-only controls carry a shadcn tooltip.

## Tasks

- **T1** — `src/lib/theme.ts`: `pickTheme` (stored choice, else system),
  `resolveTheme`, `applyTheme` (`.dark` class plus `color-scheme`) and
  `setTheme` (persist in `localStorage` under `sports.theme` and notify), with a
  `useTheme` hook built on `useSyncExternalStore`.
- **T2** — `src/routes/__root.tsx`: an inline head script applies the stored or
  system theme before the body paints.
- **T3** — `src/components/app/theme-toggle.tsx`: icon-only ghost button in the
  top bar, sun in dark mode and moon in light, with the shadcn tooltip.
- **T4** — Tests for `pickTheme`, and the rule documented in `DESIGN.md`.

## Log

- **L1** — Two states, not three: the toggle always stores an explicit
  `light`/`dark`, and only the absence of a value falls back to the system. A
  "system" third state would need a second control nobody asked for.
- **L2** — The hook's server snapshot is light, so hydration starts from the
  light icon and settles once the stored class is read; `useSyncExternalStore`
  re-renders without a hydration mismatch.
- **L3** — Verification: `vp check`, `vp test` and `vp build` passed.
