import { HugeiconsIcon } from "@hugeicons/react";
import { Cancel01Icon, CheckmarkCircle02Icon } from "@hugeicons/core-free-icons";

import { ErrorNotice } from "@/components/app/page";
import { Button } from "@/components/shadcn/button";
import {
  Sheet,
  SheetClose,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
} from "@/components/shadcn/sheet";
import { Spinner } from "@/components/shadcn/spinner";

/**
 * The one form surface: a right-side sheet with a paper body, a fixed footer
 * and the API error in place. Forms keep their own react-hook-form instance.
 */
export function FormSheet({
  open,
  onOpenChange,
  title,
  description,
  children,
  submitLabel,
  isPending,
  error,
  onSubmit,
  submitDisabled,
  secondaryAction,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description?: string;
  children: React.ReactNode;
  submitLabel: string;
  isPending: boolean;
  error?: unknown;
  onSubmit: React.FormEventHandler<HTMLFormElement>;
  submitDisabled?: boolean;
  secondaryAction?: React.ReactNode;
}) {
  return (
    <Sheet open={open} onOpenChange={onOpenChange}>
      <SheetContent
        side="right"
        showCloseButton={false}
        className="bg-background! w-full! gap-0 p-0 sm:max-w-lg!"
      >
        <SheetHeader className="bg-bar text-bar-foreground border-brand relative gap-1 border-b-4 p-5 pr-14">
          <SheetTitle className="page-title text-bar-foreground text-2xl">{title}</SheetTitle>
          {description ? (
            <SheetDescription className="text-bar-foreground/65 max-w-[48ch] text-xs">
              {description}
            </SheetDescription>
          ) : null}
          <SheetClose
            aria-label="Cerrar"
            className="text-bar-foreground hover:bg-white/10 absolute top-4 right-4 grid size-8 place-items-center rounded-[2px]"
          >
            <HugeiconsIcon icon={Cancel01Icon} strokeWidth={2} className="size-4" />
          </SheetClose>
        </SheetHeader>

        <form className="flex min-h-0 flex-1 flex-col" onSubmit={onSubmit} noValidate>
          <div className="grid min-h-0 flex-1 content-start gap-4 overflow-y-auto p-5">
            {children}
            {error ? <ErrorNotice error={error} /> : null}
          </div>
          <SheetFooter className="bg-card flex-row items-center gap-2 border-t p-4">
            <Button type="button" variant="ghost" onClick={() => onOpenChange(false)}>
              Cancelar
            </Button>
            {secondaryAction}
            <span className="flex-1" />
            <Button type="submit" disabled={isPending || submitDisabled}>
              {isPending ? (
                <Spinner />
              ) : (
                <HugeiconsIcon icon={CheckmarkCircle02Icon} strokeWidth={2} />
              )}
              {submitLabel}
            </Button>
          </SheetFooter>
        </form>
      </SheetContent>
    </Sheet>
  );
}
