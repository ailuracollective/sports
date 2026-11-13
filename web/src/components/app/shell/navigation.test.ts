import { describe, expect, it } from "vite-plus/test";

import { currentDestination } from "./navigation";

describe("navigation", () => {
  it("keeps Resumen as its own destination", () => {
    expect(currentDestination("/")?.label).toBe("Resumen");
  });

  it("keeps Campeonatos as its own destination", () => {
    expect(currentDestination("/championships")?.label).toBe("Campeonatos");
    expect(currentDestination("/championships/championship-1")?.label).toBe("Campeonatos");
  });

  it("keeps Equipos as its own destination", () => {
    expect(currentDestination("/teams")?.label).toBe("Equipos");
    expect(currentDestination("/teams/team-1")?.label).toBe("Equipos");
  });

  it("keeps Jugadores as its own destination", () => {
    expect(currentDestination("/athletes")?.label).toBe("Jugadores");
    expect(currentDestination("/athletes/athlete-1")?.label).toBe("Jugadores");
  });

  it("marks Registro on every page of the hub", () => {
    expect(currentDestination("/settings")?.label).toBe("Registro");
    expect(currentDestination("/settings/api")?.label).toBe("Registro");
    expect(currentDestination("/roles/role-1")?.label).toBe("Registro");
    expect(currentDestination("/modalities/modality-1")?.label).toBe("Registro");
    expect(currentDestination("/neighborhoods/neighborhood-1")?.label).toBe("Registro");
  });

  it("leaves the personal account out of both destinations", () => {
    expect(currentDestination("/account")).toBeUndefined();
  });
});
