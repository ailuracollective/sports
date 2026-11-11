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
