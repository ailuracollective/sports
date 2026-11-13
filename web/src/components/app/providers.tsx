import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { useState } from "react";

import "@/lib/logger";
import { Toaster } from "@/components/shadcn/toast";
import { TooltipProvider } from "@/components/shadcn/tooltip";

export function Providers({ children }: { children: React.ReactNode }) {
  const [client] = useState(
    () =>
      new QueryClient({
        defaultOptions: {
          queries: { staleTime: 30_000, retry: 1, refetchOnWindowFocus: false },
        },
      }),
  );

  return (
    <QueryClientProvider client={client}>
      <TooltipProvider>
        <Toaster>{children}</Toaster>
      </TooltipProvider>
    </QueryClientProvider>
  );
}
