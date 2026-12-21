// @vitest-environment jsdom
import { cleanup, fireEvent, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { renderAdmin, signedIn, stubServer, resetAdminTests } from "../shared/testSupport";

afterEach(() => {
  cleanup();
  resetAdminTests();
});

describe("journal", () => {
  it("est le premier onglet de la page Logs, l'autre montre les appels à l'IA (FR-031, FR-044)", async () => {
    stubServer({ ...signedIn, "GET /events": () => Response.json([]),
      "GET /activity": () => Response.json({ events: [] }) });
    renderAdmin("/logs");

    expect(await screen.findByRole("tab", { name: "Journal", selected: true })).toBeTruthy();
    fireEvent.click(screen.getByRole("tab", { name: "Logs" }));
    expect(await screen.findByText("Aucun appel pour ces critères.")).toBeTruthy();
    expect(screen.getByRole("tab", { name: "Logs", selected: true })).toBeTruthy();
  });

  it("affiche qui a fait quoi (FR-031)", async () => {
    stubServer({
      ...signedIn,
      "GET /events": () => Response.json([
        { at: "2026-12-10T08:00:00Z", actor: "admin", action: "activate", role: "llm", from: "rules", to: "local", result: "ok" },
        { at: "2026-12-10T07:59:00Z", actor: "inconnu", action: "login", result: "failed" },
      ]),
    });
    renderAdmin();
    fireEvent.click(await screen.findByRole("link", { name: "Journal des modifications" }));
    expect(await screen.findByText("Activation · LLM · rules → local")).toBeTruthy();
    expect(screen.getByText("Échec")).toBeTruthy();
  });
});
