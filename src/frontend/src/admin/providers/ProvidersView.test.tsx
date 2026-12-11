// @vitest-environment jsdom
import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { renderAdmin, roles, row, signedIn, stubServer, resetAdminTests } from "../shared/testSupport";

afterEach(() => {
  cleanup();
  resetAdminTests();
});

describe("fournisseurs", () => {
  it("liste les fournisseurs des deux rôles et l'actif de chacun (FR-028)", async () => {
    stubServer({ ...signedIn, "GET /providers": () => Response.json(roles()) });
    renderAdmin();
    expect(await screen.findByText("local")).toBeTruthy();
    expect(screen.getAllByText("whisper")).toHaveLength(2); // encadré du rôle actif et ligne du tableau
    expect(screen.getAllByText("Sans IA (règles)").length).toBeGreaterThan(0);
  });

  it("interdit d'activer sans test, puis l'autorise après un test réussi (FR-030)", async () => {
    let tested: string | null = null;
    const calls = stubServer({
      ...signedIn,
      "GET /providers": () => Response.json(roles(tested)),
      "POST /providers/test": () => { tested = new Date().toISOString(); return Response.json({ ok: true, latencyMs: 12, detail: "ok" }); },
      "POST /providers/activate": () => Response.json(roles(tested)),
    });
    renderAdmin();
    await screen.findByText("local");
    const activate = () => within(row("local")).getByRole("button", { name: "Activer local" }) as HTMLButtonElement;
    expect(activate().disabled).toBe(true);
    fireEvent.click(within(row("local")).getByRole("button", { name: "Tester local" }));
    expect((await screen.findByText(/Test réussi \(12 ms\)/)).textContent).toContain("local");
    await waitFor(() => expect(activate().disabled).toBe(false));
    fireEvent.click(activate());
    await waitFor(() => expect(calls.some((c) => c.key === "POST /providers/activate")).toBe(true));
    expect(calls.find((c) => c.key === "POST /providers/activate")?.body)
      .toEqual({ role: "llm", name: "local", acceptsExternalData: false });
  });

  it("demande un accord explicite avant d'activer un fournisseur en ligne (NFR-007)", async () => {
    const calls = stubServer({
      ...signedIn,
      "GET /providers": () => Response.json(roles(new Date().toISOString())),
      "POST /providers/activate": () => Response.json(roles()),
    });
    renderAdmin();
    await screen.findByText("online");
    fireEvent.click(within(row("online")).getByRole("button", { name: "Activer online" }));
    const confirm = await screen.findByRole("button", { name: "Activer" });
    expect((confirm as HTMLButtonElement).disabled).toBe(true);
    fireEvent.click(screen.getByRole("checkbox"));
    fireEvent.click(confirm);
    await waitFor(() => expect(calls.find((c) => c.key === "POST /providers/activate")?.body)
      .toEqual({ role: "llm", name: "online", acceptsExternalData: true }));
  });

  it("signale un fournisseur sans clé et empêche de le tester (FR-030)", async () => {
    stubServer({ ...signedIn, "GET /providers": () => Response.json(roles()) });
    renderAdmin();
    await screen.findByText("nokey");
    expect((within(row("nokey")).getByRole("button", { name: "Tester nokey" }) as HTMLButtonElement).disabled).toBe(true);
    expect(within(row("nokey")).getAllByText("Clé manquante").length).toBeGreaterThan(0);
  });

  it("explique un refus du serveur en phrase simple", async () => {
    stubServer({
      ...signedIn,
      "GET /providers": () => Response.json(roles()),
      "POST /providers/test": () => Response.json({ ok: false, latencyMs: 5, detail: "unreachable" }),
    });
    renderAdmin();
    await screen.findByText("local");
    fireEvent.click(within(row("local")).getByRole("button", { name: "Tester local" }));
    expect(await screen.findByText(/ne répond pas/)).toBeTruthy();
  });

  it("filtre par recherche et par fournisseurs actifs", async () => {
    stubServer({ ...signedIn, "GET /providers": () => Response.json(roles()) });
    renderAdmin();
    await screen.findByText("local");
    fireEvent.change(screen.getByLabelText("Rechercher un fournisseur"), { target: { value: "whis" } });
    expect(screen.queryByText("local")).toBeNull();
    expect(within(screen.getByRole("table")).getByText("whisper")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Rechercher un fournisseur"), { target: { value: "zzz" } });
    expect(screen.getByText("Aucun fournisseur ne correspond.")).toBeTruthy();
  });
});
