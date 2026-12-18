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

describe("fournisseurs d'IA", () => {
  it("montre les actions et les fournisseurs avec leurs modèles (FR-042, FR-043)", async () => {
    stubServer({ ...signedIn, "GET /ai": () => Response.json(aiView()) });
    await open();
    expect(screen.getAllByText("qwen-test").length).toBeGreaterThan(1);
    expect(screen.getByText("Sort de la machine")).toBeTruthy();
    expect(screen.getAllByText("Reste sur la machine").length).toBeGreaterThan(0);
  });

  it("teste un modèle et affiche le résultat", async () => {
    const calls = stubServer({
      ...signedIn,
      "GET /ai": () => Response.json(aiView()),
      "POST /ai/models/m1/test": () => Response.json({ ok: true, latencyMs: 120, detail: "ok" }),
    });
    await open();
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
    await open();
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
    await open();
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
    await open();
    fireEvent.click(screen.getAllByRole("button", { name: "Ajouter un modèle" })[0]!);
    expect(await screen.findByText(/n'a pas pu être lue/)).toBeTruthy();
  });
});
