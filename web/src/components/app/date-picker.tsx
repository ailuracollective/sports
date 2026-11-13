import { useState } from "react";
import { HugeiconsIcon } from "@hugeicons/react";
import { Calendar03Icon } from "@hugeicons/core-free-icons";
import { es } from "date-fns/locale";

import { Button } from "@/components/shadcn/button";
import { Calendar } from "@/components/shadcn/calendar";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/shadcn/popover";

type DatePickerProps = {
  value?: string;
  onChange: (value: string) => void;
  id?: string;
  disabled?: boolean;
  placeholder?: string;
  minDate?: string;
  maxDate?: string;
  "aria-invalid"?: boolean;
  "aria-describedby"?: string;
};

function parseDate(value?: string): Date | undefined {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value ?? "");
  if (!match) return undefined;
  const date = new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3]));
  return Number.isNaN(date.getTime()) ? undefined : date;
}

function formatDate(date: Date): string {
  const pad = (value: number) => String(value).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
}

/** shadcn's date picker: a popover trigger plus the calendar composite. */
export function DatePicker({
  value,
  onChange,
  id,
  disabled,
  placeholder = "Selecciona una fecha",
  minDate,
  maxDate,
  ...aria
}: DatePickerProps) {
  const [open, setOpen] = useState(false);
  const selected = parseDate(value);
  const min = parseDate(minDate);
  const max = parseDate(maxDate);
  const unavailable =
    min && max
      ? { before: min, after: max }
      : min
        ? { before: min }
        : max
          ? { after: max }
          : undefined;

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger
        render={
          <Button
            id={id}
            type="button"
            variant="outline"
            disabled={disabled}
            aria-invalid={aria["aria-invalid"]}
            aria-describedby={aria["aria-describedby"]}
            className="w-full justify-start font-normal"
          >
            <HugeiconsIcon
              icon={Calendar03Icon}
              strokeWidth={2}
              className="text-muted-foreground"
            />
            {selected ? (
              // react-doctor-disable-next-line react-doctor/no-locale-format-in-render
              selected.toLocaleDateString("es-ES")
            ) : (
              <span className="text-muted-foreground">{placeholder}</span>
            )}
          </Button>
        }
      />
      <PopoverContent className="w-auto p-0" align="start">
        <Calendar
          mode="single"
          selected={selected}
          onSelect={(date) => {
            if (!date) return;
            onChange(formatDate(date));
            setOpen(false);
          }}
          locale={es}
          captionLayout="dropdown"
          startMonth={new Date(1900, 0)}
          endMonth={new Date(2100, 11)}
          disabled={unavailable}
          autoFocus
        />
      </PopoverContent>
    </Popover>
  );
}
