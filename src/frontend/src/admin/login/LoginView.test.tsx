// @vitest-environment jsdom
import { cleanup, fireEvent, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { renderAdmin, stubServer, resetAdminTests } from "../shared/testSupport";

afterEach(() => {
  cleanup();
  resetAdminTests();
});

describe("connexion", () => {
  it("demande l'identifiant sans session et dit l'erreur sans la détailler (NFR-005)", async () => {
    stubServer({
      "GET /session": () => Response.json({ error: "non authentifié" }, { status: 401 }),
      "POST /login": () => Response.json({ error: "x" }, { status: 401 }),
    });
    renderAdmin();
    fireEvent.change(await screen.findByLabelText(/Identifiant/), { target: { value: "admin" } });
    const password = screen.getByLabelText(/Mot de passe/) as HTMLInputElement;
    fireEvent.change(password, { target: { value: "faux" } });
    fireEvent.click(screen.getByRole("button", { name: "Se connecter" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Identifiant ou mot de passe incorrect.");
    expect(password.value).toBe("");
  });

  it("dit que l'accès est bloqué après trop d'essais", async () => {
    stubServer({
      "GET /session": () => Response.json({}, { status: 401 }),
      "POST /login": () => Response.json({ error: "x" }, { status: 429 }),
    });
    renderAdmin();
    fireEvent.change(await screen.findByLabelText(/Identifiant/), { target: { value: "admin" } });
    fireEvent.change(screen.getByLabelText(/Mot de passe/), { target: { value: "x" } });
    fireEvent.click(screen.getByRole("button", { name: "Se connecter" }));
    expect((await screen.findByRole("alert")).textContent).toContain("Trop d'essais");
  });
});
