// @vitest-environment jsdom
import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { renderAdmin, signedIn, stubServer, resetAdminTests } from "../shared/testSupport";

afterEach(() => {
  cleanup();
  resetAdminTests();
});

const activity = {
  events: [
    { at: "2026-12-21T10:00:05Z", action: "understanding", provider: "online", model: "gros-modele", rank: 1,
      durationMs: 4300, result: "ok", intent: "sale" },
    { at: "2026-12-21T10:00:00Z", action: "understanding", provider: "local", model: "qwen-test", rank: 0,
      durationMs: 9000, result: "timeout" },
  ],
};

describe("logs (FR-044)", () => {
  it("montre les appels et le relais", async () => {
    stubServer({ ...signedIn, "GET /activity": () => Response.json(activity) });
    renderAdmin("/logs/ia");

    expect(await screen.findByText("Délai dépassé")).toBeTruthy();
    expect(screen.getByText("Relais 1")).toBeTruthy();
    expect(screen.getByText("Principal")).toBeTruthy();
    expect(screen.getByText("4,3 s")).toBeTruthy();
  });

  it("n'affiche ni n'envoie jamais de texte de commerçante", async () => {
    stubServer({ ...signedIn, "GET /activity": () => Response.json(activity) });
    renderAdmin("/logs/ia");

    await screen.findByText("Délai dépassé");
    expect(document.body.textContent).not.toMatch(/j'ai vendu/i);
  });

  it("écrit l'action en toutes lettres et propose les filtres dans le tableau", async () => {
    stubServer({ ...signedIn, "GET /activity": () => Response.json(activity) });
    renderAdmin("/logs/ia");

    expect((await screen.findAllByText("Compréhension")).length).toBe(2);
    expect(screen.getByRole("button", { name: /filtres/i })).toBeTruthy();
    expect(screen.queryByRole("combobox", { name: "Résultat" })).toBeNull(); // plus de filtres au-dessus du tableau
  });

  it("vide les logs seulement après confirmation", async () => {
    const calls = stubServer({ ...signedIn, "GET /activity": () => Response.json(activity),
      "DELETE /activity": () => Response.json({ ok: true }) });
    renderAdmin("/logs/ia");
    await screen.findByText("Délai dépassé");

    fireEvent.click(screen.getByRole("button", { name: "Vider les logs" }));
    expect(await screen.findByText("Vider les logs ?")).toBeTruthy();
    expect(calls.some((call) => call.key === "DELETE /activity")).toBe(false);
    fireEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Vider les logs" }));

    await waitFor(() => expect(calls.some((call) => call.key === "DELETE /activity")).toBe(true));
  });

  it("ne vide rien si on annule", async () => {
    const calls = stubServer({ ...signedIn, "GET /activity": () => Response.json(activity) });
    renderAdmin("/logs/ia");
    await screen.findByText("Délai dépassé");

    fireEvent.click(screen.getByRole("button", { name: "Vider les logs" }));
    fireEvent.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Annuler" }));

    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(calls.some((call) => call.key.startsWith("DELETE"))).toBe(false);
  });

  it("dit quand rien n'a été appelé", async () => {
    stubServer({ ...signedIn, "GET /activity": () => Response.json({ events: [] }) });
    renderAdmin("/logs/ia");

    expect(await screen.findByText("Aucun appel pour ces critères.")).toBeTruthy();
  });
});
