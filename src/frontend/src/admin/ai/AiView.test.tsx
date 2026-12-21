// @vitest-environment jsdom
import { cleanup, fireEvent, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { aiView, renderAdmin, resetAdminTests, signedIn, stubServer } from "../shared/testSupport";

afterEach(() => {
  cleanup();
  resetAdminTests();
});

const open = async () => {
  renderAdmin();
  fireEvent.click(await screen.findByRole("link", { name: "Fournisseurs d'IA" }));
  await screen.findByText("Compréhension des écritures");
};

/** Les fournisseurs et leurs modèles sont dans le second onglet. */
const openProviders = async () => {
  await open();
  fireEvent.click(screen.getByRole("tab", { name: "Fournisseurs et modèles" }));
  await screen.findByRole("button", { name: "Nouveau fournisseur" });
};

describe("fournisseurs d'IA", () => {
  it("filtre les modèles avec la barre de recherche, sans toucher aux autres fournisseurs inutilement", async () => {
    stubServer({ ...signedIn, "GET /ai": () => Response.json(aiView()) });
    await openProviders();

    fireEvent.change(screen.getByRole("searchbox", { name: "Rechercher un modèle" }), { target: { value: "gros" } });

    expect(screen.getByText("gros-modele")).toBeTruthy();
    expect(screen.queryByText("qwen-test", { selector: "p, span" })).toBeNull();
    fireEvent.change(screen.getByRole("searchbox", { name: "Rechercher un modèle" }), { target: { value: "zzz" } });
    expect(screen.getByText("Aucun modèle ne correspond.")).toBeTruthy();
  });

  it("montre les actions et les fournisseurs avec leurs modèles (FR-042, FR-043)", async () => {
    stubServer({ ...signedIn, "GET /ai": () => Response.json(aiView()) });
    await open();
    expect(screen.getAllByText("qwen-test").length).toBeGreaterThan(0); // liste de l'action, premier onglet
    expect(screen.queryByText("Cloud")).toBeNull(); // les fournisseurs sont dans l'autre onglet
    fireEvent.click(screen.getByRole("tab", { name: "Fournisseurs et modèles" }));
    expect(await screen.findByText("Cloud")).toBeTruthy();
    expect(screen.getAllByText("Local").length).toBeGreaterThan(0);
  });

  it("teste un modèle et affiche le résultat", async () => {
    const calls = stubServer({
      ...signedIn,
      "GET /ai": () => Response.json(aiView()),
      "POST /ai/models/m1/test": () => Response.json({ ok: true, latencyMs: 120, detail: "ok" }),
    });
    await openProviders();
    fireEvent.click(screen.getAllByRole("button", { name: "Tester" })[0]!);
    await waitFor(() => expect(calls.some((c) => c.key === "POST /ai/models/m1/test")).toBe(true));
    expect(await screen.findByText(/qwen-test : /)).toBeTruthy();
  });

  it("monte un modèle sans jamais envoyer de clé (FR-042)", async () => {
    const calls = stubServer({
      ...signedIn,
      "GET /ai": () => Response.json(aiView()),
      "POST /ai/providers": () => Response.json({ id: "p3" }),
    });
    await openProviders();
    fireEvent.click(screen.getByRole("button", { name: "Nouveau fournisseur" }));
    const dialog = await screen.findByRole("dialog");
    fireEvent.change(within(dialog).getByLabelText("Nom"), { target: { value: "autre" } });
    fireEvent.change(within(dialog).getByLabelText("Adresse"), { target: { value: "http://autre:1/v1" } });
    fireEvent.click(within(dialog).getByRole("button", { name: "Enregistrer" }));
    await waitFor(() => expect(calls.some((c) => c.key === "POST /ai/providers")).toBe(true));
    const body = calls.find((c) => c.key === "POST /ai/providers")!.body as Record<string, unknown>;
    expect(Object.keys(body)).not.toContain("apiKey");
    expect(body.apiKeyEnv).toBe("");
  });

  it("préremplit le formulaire d'après le type lu en base et propose les modèles du fournisseur (FR-042)", async () => {
    const calls = stubServer({
      ...signedIn,
      "GET /ai": () => Response.json(aiView()),
      "GET /ai/providers/p1/available-models": () => Response.json({ models: ["qwen-test", "autre-modele"] }),
    });
    await openProviders();
    fireEvent.click(screen.getByRole("button", { name: "Nouveau fournisseur" }));
    const dialog = await screen.findByRole("dialog");
    expect((within(dialog).getByLabelText("Adresse") as HTMLInputElement).value).toBe("http://host.docker.internal:11434/v1");
    expect((within(dialog).getByLabelText("Nom") as HTMLInputElement).value).toBe("ollama");
    fireEvent.click(within(dialog).getByRole("button", { name: "Annuler" }));
    fireEvent.click(screen.getAllByRole("button", { name: "Ajouter un modèle" })[0]!);
    await screen.findByText(/2 modèles proposés/);
    expect(calls.some((c) => c.key === "GET /ai/providers/p1/available-models")).toBe(true);
  });

  it("laisse taper le nom du modèle quand la liste du fournisseur échoue", async () => {
    stubServer({
      ...signedIn,
      "GET /ai": () => Response.json(aiView()),
      "GET /ai/providers/p1/available-models": () => Response.json({ error: "unreachable" }, { status: 502 }),
    });
    await openProviders();
    fireEvent.click(screen.getAllByRole("button", { name: "Ajouter un modèle" })[0]!);
    expect(await screen.findByText(/n'a pas pu être lue/)).toBeTruthy();
  });

  it("envoie la clé saisie en écriture seule, dans un champ masqué (FR-042)", async () => {
    const calls = stubServer({
      ...signedIn,
      "GET /ai": () => Response.json(aiView()),
      "POST /ai/providers": () => Response.json({ id: "p3" }),
    });
    await openProviders();
    fireEvent.click(screen.getByRole("button", { name: "Nouveau fournisseur" }));
    const dialog = await screen.findByRole("dialog");
    const field = within(dialog).getByLabelText("Clé d'API") as HTMLInputElement;
    expect(field.type).toBe("password");
    expect(field.disabled).toBe(false);
    fireEvent.change(within(dialog).getByLabelText("Adresse"), { target: { value: "http://autre:1/v1" } });
    fireEvent.change(field, { target: { value: "sk-clef-fictive-123" } });
    fireEvent.click(within(dialog).getByRole("button", { name: "Enregistrer" }));
    await waitFor(() => expect(calls.some((c) => c.key === "POST /ai/providers")).toBe(true));
    expect((calls.find((c) => c.key === "POST /ai/providers")!.body as Record<string, unknown>).apiKey).toBe("sk-clef-fictive-123");
  });

  it("n'affiche jamais une clé enregistrée et la garde si le champ reste vide", async () => {
    const calls = stubServer({
      ...signedIn,
      "GET /ai": () => Response.json(aiView()),
      "PUT /ai/providers/p2": () => Response.json({ id: "p2" }),
    });
    await openProviders();
    fireEvent.click(screen.getByRole("button", { name: "Modifier online" }));
    const dialog = await screen.findByRole("dialog");
    const field = within(dialog).getByLabelText("Clé d'API") as HTMLInputElement;
    expect(field.value).toBe("");
    expect(field.placeholder).toMatch(/laisser vide/);
    fireEvent.click(within(dialog).getByRole("button", { name: "Enregistrer" }));
    await waitFor(() => expect(calls.some((c) => c.key === "PUT /ai/providers/p2")).toBe(true));
    const body = calls.find((c) => c.key === "PUT /ai/providers/p2")!.body as Record<string, unknown>;
    expect(body).not.toHaveProperty("apiKey");
    expect(body).not.toHaveProperty("clearKey");
  });

  it("retire une clé enregistrée sur demande", async () => {
    const calls = stubServer({
      ...signedIn,
      "GET /ai": () => Response.json(aiView()),
      "PUT /ai/providers/p2": () => Response.json({ id: "p2" }),
    });
    await openProviders();
    fireEvent.click(screen.getByRole("button", { name: "Modifier online" }));
    const dialog = await screen.findByRole("dialog");
    fireEvent.click(within(dialog).getByLabelText("Retirer la clé enregistrée"));
    fireEvent.click(within(dialog).getByRole("button", { name: "Enregistrer" }));
    await waitFor(() => expect(calls.some((c) => c.key === "PUT /ai/providers/p2")).toBe(true));
    expect((calls.find((c) => c.key === "PUT /ai/providers/p2")!.body as Record<string, unknown>).clearKey).toBe(true);
  });

  it("désactive le champ de la clé quand le serveur n'a pas de clé maître", async () => {
    stubServer({ ...signedIn, "GET /ai": () => Response.json(aiView("2026-12-10T08:00:00Z", false)) });
    await openProviders();
    fireEvent.click(screen.getByRole("button", { name: "Nouveau fournisseur" }));
    const dialog = await screen.findByRole("dialog");
    expect((within(dialog).getByLabelText("Clé d'API") as HTMLInputElement).disabled).toBe(true);
    expect(within(dialog).getByText(/AI_KEY_SECRET/)).toBeTruthy();
  });

  it("importe d'un coup les modèles cochés dans la liste du fournisseur", async () => {
    const calls = stubServer({
      ...signedIn,
      "GET /ai": () => Response.json(aiView()),
      "GET /ai/providers/p2/available-models": () => Response.json({ models: ["a/chat-1", "a/embed-2", "a/autre"] }),
      "POST /ai/providers/p2/models": () => Response.json({ id: "m9" }),
    });
    await openProviders();
    fireEvent.click(screen.getAllByRole("button", { name: "Importer les modèles" })[1]);
    const dialog = await screen.findByRole("dialog");
    fireEvent.click(await within(dialog).findByLabelText("a/chat-1"));
    fireEvent.click(within(dialog).getByLabelText("a/embed-2"));
    fireEvent.click(within(dialog).getByRole("button", { name: "Importer (2)" }));
    await waitFor(() => expect(calls.filter((c) => c.key === "POST /ai/providers/p2/models")).toHaveLength(2));
    const kinds = calls.filter((c) => c.key === "POST /ai/providers/p2/models").map((c) => (c.body as { kind: string }).kind);
    expect(kinds).toEqual(["text", "embedding"]);
  });

  it("coche tout ce qui est affiché d'un clic, et le compteur suit", async () => {
    stubServer({
      ...signedIn,
      "GET /ai": () => Response.json(aiView()),
      "GET /ai/providers/p2/available-models": () => Response.json({ models: ["a/chat-1", "a/chat-2", "b/autre"] }),
    });
    await openProviders();
    fireEvent.click(screen.getAllByRole("button", { name: "Importer les modèles" })[1]);
    const dialog = await screen.findByRole("dialog");
    await within(dialog).findByText("a/chat-1");
    fireEvent.change(within(dialog).getByLabelText("Rechercher"), { target: { value: "a/" } });
    fireEvent.click(within(dialog).getByLabelText("Tout sélectionner"));
    expect(within(dialog).getByText("2 sélectionné(s) sur 2")).toBeTruthy();
    expect(within(dialog).getByRole("button", { name: "Importer (2)" })).toBeTruthy();
  });
});
