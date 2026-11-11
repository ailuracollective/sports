import { HeadContent, Scripts, createRootRoute } from "@tanstack/react-router";
import appCss from "../styles.css?url";

import { Providers } from "@/components/app/providers";
import { NotFoundPage, RouteError } from "@/components/app/page";

export const Route = createRootRoute({
  head: () => ({
    meta: [
      {
        charSet: "utf-8",
      },
      {
        name: "viewport",
        content: "width=device-width, initial-scale=1, viewport-fit=cover",
      },
      {
        title: "Sports",
      },
    ],
    links: [{ rel: "stylesheet", href: appCss }],
  }),
  shellComponent: RootDocument,
  notFoundComponent: NotFoundPage,
  errorComponent: RouteError,
});

// Runs before the body paints so a dark preference never flashes light. It
// duplicates the decision in src/lib/theme.ts, which takes over after
// hydration; keep the storage key in sync.
const themeScript = `(function(){try{var s=localStorage.getItem("sports.theme"),d=s==="dark"||(s!=="light"&&matchMedia("(prefers-color-scheme: dark)").matches),e=document.documentElement;e.classList.toggle("dark",d);e.style.colorScheme=d?"dark":"light"}catch(_){}})()`;

function RootDocument({ children }: { children: React.ReactNode }) {
  // The inline script adds class/style to <html> before hydration; without this
  // React reports those attributes as a mismatch and never patches them.
  return (
    <html lang="es" suppressHydrationWarning>
      <head>
        <script dangerouslySetInnerHTML={{ __html: themeScript }} />
        <HeadContent />
      </head>
      <body>
        <Providers>{children}</Providers>

        <Scripts />
      </body>
    </html>
  );
}
