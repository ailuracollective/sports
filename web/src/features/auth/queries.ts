import { useQuery } from "@tanstack/react-query";

import { useSession } from "@/lib/api/session";
import { auth } from "./api";

export const authKeys = {
  me: ["me"] as const,
};

export function useMe() {
  const session = useSession();
  return useQuery({
    queryKey: authKeys.me,
    queryFn: auth.me,
    enabled: session !== null,
    retry: false,
  });
}
