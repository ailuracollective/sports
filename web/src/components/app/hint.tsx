import { useEffect, useRef, useState } from "react";

import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/shadcn/tooltip";

// Hint shows the full value of a truncated text in the shadcn tooltip. The
// tooltip only opens while the text is actually cut off, so a value that is
// fully visible does not repeat itself on hover. It replaces the native `title`
// attribute, whose browser bubble ignores the design system. The text stays in
// the DOM, so screen readers always receive the untruncated value.
export function Hint({
  label,
  className,
  children,
}: {
  label?: string;
  className?: string;
  children: React.ReactNode;
}) {
  const ref = useRef<HTMLSpanElement>(null);
  const [truncated, setTruncated] = useState(false);

  useEffect(() => {
    const element = ref.current;
    if (!element) return;
    const measure = () => setTruncated(element.scrollWidth > element.clientWidth);
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    return () => observer.disconnect();
  }, [label]);

  if (!label) {
    return <span className={className}>{children}</span>;
  }

  return (
    <Tooltip>
      <TooltipTrigger
        disabled={!truncated}
        render={
          <span ref={ref} className={className}>
            {children}
          </span>
        }
      />
      <TooltipContent>{label}</TooltipContent>
    </Tooltip>
  );
}
