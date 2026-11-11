import { describe, expect, it } from "vite-plus/test";

import { currentDestination } from "./navigation";

describe("navigation", () => {
  it("keeps Resumen as its own destination", () => {
    expect(currentDestination("/")?.label).toBe("Resumen");
  });

  it("keeps Instituciones as its own destination", () => {
    expect(currentDestination("/institutions")?.label).toBe("Instituciones");
    expect(currentDestination("/institutions/institution-1")?.label).toBe("Instituciones");
    expect(currentDestination("/teams/team-1")?.label).toBe("Instituciones");
  });

  it("keeps Deportistas as its own destination", () => {
    expect(currentDestination("/athletes")?.label).toBe("Deportistas");
    expect(currentDestination("/athletes/athlete-1")?.label).toBe("Deportistas");
  });

  it("marks Configuración on every page of the hub", () => {
    expect(currentDestination("/settings")?.label).toBe("Configuración");
    expect(currentDestination("/settings/api")?.label).toBe("Configuración");
    expect(currentDestination("/roles/role-1")?.label).toBe("Configuración");
    expect(currentDestination("/modalities/modality-1")?.label).toBe("Configuración");
    expect(currentDestination("/neighborhoods/neighborhood-1")?.label).toBe("Configuración");
  });

  it("leaves the personal account out of both destinations", () => {
    expect(currentDestination("/account")).toBeUndefined();
  });
});
