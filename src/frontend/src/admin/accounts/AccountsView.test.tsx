// @vitest-environment jsdom
import { cleanup, fireEvent, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { renderAdmin, resetAdminTests, signedIn, stubServer } from "../shared/testSupport";

afterEach(() => {
  cleanup();
  resetAdminTests();
});

const account = (blocked = false) => ({ ref: "0123456789abcdef", phoneHint: "+225 •• •• •• •• 01", createdAt: "2026-12-18T10:00:00Z", blocked });

describe("comptes (FR-038)", () => {
  it("montre le numéro masqué et l'état, jamais le numéro entier", async () => {
    stubServer({ ...signedIn, "GET /accounts": () => Response.json([account()]) });
    renderAdmin("/comptes");
    expect(await screen.findByText("+225 •• •• •• •• 01")).toBeTruthy();
    expect(screen.getByText("Actif")).toBeTruthy();
    expect(document.body.textContent).not.toContain("0700000001");
  });

  it("dit qu'il n'y a aucun compte quand la liste est vide", async () => {
    stubServer({ ...signedIn, "GET /accounts": () => Response.json([]) });
    renderAdmin("/comptes");
    expect(await screen.findByText("Aucun compte pour l'instant.")).toBeTruthy();
  });

  it("demande confirmation avant de bloquer, puis bloque", async () => {
    const calls = stubServer({
      ...signedIn,
      "GET /accounts": () => Response.json([account()]),
      "POST /accounts/0123456789abcdef/block": () => Response.json([account(true)]),
    });
    renderAdmin("/comptes");
    fireEvent.click(await screen.findByRole("button", { name: "Bloquer : +225 •• •• •• •• 01" }));
    expect(await screen.findByText("Bloquer ce compte ?")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Bloquer" }));
    await waitFor(() => expect(calls.some((c) => c.key === "POST /accounts/0123456789abcdef/block")).toBe(true));
    expect(await screen.findByText("Bloqué")).toBeTruthy();
  });

  it("débloque sans demander", async () => {
    const calls = stubServer({
      ...signedIn,
      "GET /accounts": () => Response.json([account(true)]),
      "POST /accounts/0123456789abcdef/unblock": () => Response.json([account(false)]),
    });
    renderAdmin("/comptes");
    fireEvent.click(await screen.findByRole("button", { name: "Débloquer : +225 •• •• •• •• 01" }));
    await waitFor(() => expect(calls.some((c) => c.key === "POST /accounts/0123456789abcdef/unblock")).toBe(true));
  });
});
