import { renderToStaticMarkup } from "react-dom/server";
import { describe, expect, it } from "vite-plus/test";

import { Hint } from "@/components/app/hint";
import { TooltipProvider } from "@/components/shadcn/tooltip";

function render(node: React.ReactNode) {
  return renderToStaticMarkup(<TooltipProvider>{node}</TooltipProvider>);
}

describe("Hint", () => {
  it("keeps the text and drops the native title attribute", () => {
    const html = render(
      <Hint label="Reglas de Juego 2026/27" className="block truncate">
        Reglas de Juego 2026/27
      </Hint>,
    );
    expect(html).toContain("Reglas de Juego 2026/27");
    expect(html).toContain("truncate");
    expect(html).not.toContain("title=");
  });

  it("renders a plain span without a label", () => {
    const html = render(<Hint className="block truncate">—</Hint>);
    expect(html).toBe('<span class="block truncate">—</span>');
  });
});
