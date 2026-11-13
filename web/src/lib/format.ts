const date = new Intl.DateTimeFormat("es", { dateStyle: "medium" });
const dateTime = new Intl.DateTimeFormat("es", {
  dateStyle: "medium",
  timeStyle: "short",
});

const stateLabels: Record<string, string> = {
  draft: "Borrador",
  validated: "Validado",
  published: "Publicado",
  superseded: "Sustituido",
};

const eventLabels: Record<string, string> = {
  validate: "Validación",
  publish: "Publicación",
  supersede: "Sustitución",
  return_to_draft: "Vuelta a borrador",
};

const parameterTypeLabels: Record<string, string> = {
  boolean: "booleano",
  integer: "entero",
  number: "número",
  string: "texto",
};

export function formatDate(value: string): string {
  return date.format(new Date(value));
}

/** Formats a calendar date (`YYYY-MM-DD`) in local time, without UTC shifts. */
export function formatCalendarDate(value: string): string {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value);
  if (!match) return value;
  return date.format(new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3])));
}

/** Today as a local calendar date in `YYYY-MM-DD` form. */
export function todayISO(): string {
  const now = new Date();
  const pad = (value: number) => String(value).padStart(2, "0");
  return `${now.getFullYear()}-${pad(now.getMonth() + 1)}-${pad(now.getDate())}`;
}

export function formatDateTime(value: string): string {
  return dateTime.format(new Date(value));
}

export function formatState(value: string): string {
  return stateLabels[value] ?? value;
}

export function formatEvent(value: string): string {
  return eventLabels[value] ?? value;
}

export function formatParameterType(value: string): string {
  return parameterTypeLabels[value] ?? value;
}

/** Age on a calendar reference date, never assuming today. */
export function ageAt(birthDate: string, referenceDate: string): number | undefined {
  const birth = /^(\d{4})-(\d{2})-(\d{2})$/.exec(birthDate);
  const reference = /^(\d{4})-(\d{2})-(\d{2})$/.exec(referenceDate);
  if (!birth || !reference) return undefined;
  const birthTime = Date.UTC(Number(birth[1]), Number(birth[2]) - 1, Number(birth[3]));
  const referenceTime = Date.UTC(
    Number(reference[1]),
    Number(reference[2]) - 1,
    Number(reference[3]),
  );
  if (referenceTime < birthTime) return undefined;
  const birthDateValue = new Date(birthTime);
  const referenceDateValue = new Date(referenceTime);
  let age = referenceDateValue.getUTCFullYear() - birthDateValue.getUTCFullYear();
  const month = referenceDateValue.getUTCMonth() - birthDateValue.getUTCMonth();
  if (month < 0 || (month === 0 && referenceDateValue.getUTCDate() < birthDateValue.getUTCDate())) {
    age--;
  }
  return age;
}

/** Display name with a safe fallback for records still missing name parts. */
export function displayName(name?: string, first?: string, last?: string): string {
  return name?.trim() || `${first ?? ""} ${last ?? ""}`.trim() || "Sin nombre";
}
