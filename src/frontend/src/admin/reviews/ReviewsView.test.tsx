// @vitest-environment jsdom
import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { renderAdmin, roles, signedIn, stubServer, resetAdminTests } from "../shared/testSupport";

afterEach(() => {
  cleanup();
  resetAdminTests();
});

const waiting = [
  { id: "R1", text: "j'ai vendu du riz pour cinq mil", reason: "low_confidence", queuedAt: "2026-12-10T09:00:00Z" },
  { id: "R2", text: "le marché est loin", reason: "unclear_twice", queuedAt: "2026-12-10T09:05:00Z" },
];

describe("revue humaine", () => {
  const openReviews = async () => {
    renderAdmin();
    fireEvent.click(await screen.findByRole("link", { name: "Vocaux à vérifier" }));
  };

  it("liste le texte entendu et le motif, du plus ancien au plus récent (FR-016, FR-020)", async () => {
    stubServer({ ...signedIn, "GET /providers": () => Response.json(roles()), "GET /reviews": () => Response.json(waiting) });
    await openReviews();
    expect(await screen.findByText("j'ai vendu du riz pour cinq mil")).toBeTruthy();
    expect(screen.getByText("Confiance faible")).toBeTruthy();
    expect(screen.getByText("Incompris deux fois")).toBeTruthy();
    const texts = screen.getAllByRole("row").map((r) => r.textContent ?? "");
    expect(texts.findIndex((t) => t.includes("riz"))).toBeLessThan(texts.findIndex((t) => t.includes("marché")));
  });

  it("envoie le texte corrigé au nom du coach, puis met la liste à jour (FR-021)", async () => {
    let list = waiting;
    const calls = stubServer({
      ...signedIn,
      "GET /providers": () => Response.json(roles()),
      "GET /reviews": () => Response.json(list),
      "POST /reviews/R1/resolve": () => { list = waiting.slice(1); return Response.json(list); },
    });
    await openReviews();
    const field = await screen.findByLabelText("Texte corrigé pour : j'ai vendu du riz pour cinq mil");
    fireEvent.change(field, { target: { value: "j'ai vendu du riz pour 5000 francs" } });
    fireEvent.click(screen.getByRole("button", { name: "Corriger : j'ai vendu du riz pour cinq mil" }));
    await waitFor(() => expect(screen.queryByText("j'ai vendu du riz pour cinq mil")).toBeNull());
    expect(calls.find((c) => c.key === "POST /reviews/R1/resolve")?.body).toEqual({ text: "j'ai vendu du riz pour 5000 francs" });
  });

  it("n'envoie pas une correction vide", async () => {
    const calls = stubServer({ ...signedIn, "GET /providers": () => Response.json(roles()), "GET /reviews": () => Response.json(waiting) });
    await openReviews();
    const button = await screen.findByRole("button", { name: "Corriger : j'ai vendu du riz pour cinq mil" });
    expect((button as HTMLButtonElement).disabled).toBe(true);
    expect(calls.some((c) => c.key.startsWith("POST /reviews"))).toBe(false);
  });

  it("rejette un vocal inutilisable", async () => {
    const calls = stubServer({
      ...signedIn,
      "GET /providers": () => Response.json(roles()),
      "GET /reviews": () => Response.json(waiting),
      "POST /reviews/R2/reject": () => Response.json(waiting.slice(0, 1)),
    });
    await openReviews();
    fireEvent.click(await screen.findByRole("button", { name: "Rejeter : le marché est loin" }));
    fireEvent.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Rejeter" }));
    await waitFor(() => expect(calls.some((c) => c.key === "POST /reviews/R2/reject")).toBe(true));
  });

  it("ne rejette rien quand on annule la confirmation", async () => {
    const calls = stubServer({ ...signedIn, "GET /providers": () => Response.json(roles()), "GET /reviews": () => Response.json(waiting) });
    await openReviews();
    fireEvent.click(await screen.findByRole("button", { name: "Rejeter : le marché est loin" }));
    fireEvent.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Annuler" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(calls.some((c) => c.key.includes("/reject"))).toBe(false);
  });

  it("dit quand rien n'attend de vérification", async () => {
    stubServer({ ...signedIn, "GET /providers": () => Response.json(roles()), "GET /reviews": () => Response.json([]) });
    await openReviews();
    expect(await screen.findByText("Aucun vocal à vérifier.")).toBeTruthy();
  });

  it("explique un vocal déjà traité par quelqu'un d'autre", async () => {
    stubServer({
      ...signedIn,
      "GET /providers": () => Response.json(roles()),
      "GET /reviews": () => Response.json(waiting),
      "POST /reviews/R2/reject": () => Response.json({ error: "already_done" }, { status: 409 }),
    });
    await openReviews();
    fireEvent.click(await screen.findByRole("button", { name: "Rejeter : le marché est loin" }));
    fireEvent.click(within(await screen.findByRole("dialog")).getByRole("button", { name: "Rejeter" }));
    expect((await screen.findByRole("alert")).textContent).toContain("déjà été traité");
  });
});
