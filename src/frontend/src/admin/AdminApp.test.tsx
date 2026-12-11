// @vitest-environment jsdom
import { ThemeProvider } from "@mui/material/styles";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { AdminApp } from "./AdminApp";
import { adminTheme } from "./adminTheme";

const provider = (name: string, extra: object = {}) => ({
  name, model: "m", host: "h", externalData: false, keyMissing: false, active: false, testedAt: null, ...extra,
});
const roles = (tested: string | null = null) => [
  { role: "llm", active: "rules", providers: [provider("rules", { active: true }), provider("local", { testedAt: tested }),
    provider("online", { externalData: true, testedAt: tested }), provider("nokey", { keyMissing: true })] },
  { role: "stt", active: "whisper", providers: [provider("rules"), provider("whisper", { active: true })] },
];

type Handler = (init?: RequestInit) => Response | Promise<Response>;

/** Faux serveur : une réponse par « METHODE chemin ». Le reste répond 404. */
function stubServer(routes: Record<string, Handler>) {
  const calls: Array<{ key: string; body: unknown }> = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string, init?: RequestInit) => {
    const key = `${init?.method ?? "GET"} ${url.replace("/api/admin", "")}`;
    calls.push({ key, body: init?.body ? JSON.parse(String(init.body)) : undefined });
    return routes[key]?.(init) ?? Response.json({ error: "absent" }, { status: 404 });
  }));
  return calls;
}

function renderAdmin() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <ThemeProvider theme={adminTheme}>
      <QueryClientProvider client={client}><AdminApp /></QueryClientProvider>
    </ThemeProvider>,
  );
}

const signedIn = { "GET /session": () => Response.json({ actor: "admin" }) };
const row = (name: string) => screen.getByText(name).closest("tr") as HTMLElement;

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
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

describe("journal", () => {
  it("affiche qui a fait quoi (FR-031)", async () => {
    stubServer({
      ...signedIn,
      "GET /events": () => Response.json([
        { at: "2026-12-10T08:00:00Z", actor: "admin", action: "activate", role: "llm", from: "rules", to: "local", result: "ok" },
        { at: "2026-12-10T07:59:00Z", actor: "inconnu", action: "login", result: "failed" },
      ]),
    });
    renderAdmin();
    fireEvent.click(await screen.findByRole("button", { name: "Journal des modifications" }));
    expect(await screen.findByText("Activation · LLM · rules → local")).toBeTruthy();
    expect(screen.getByText("Échec")).toBeTruthy();
  });
});

const waiting = [
  { id: "R1", text: "j'ai vendu du riz pour cinq mil", reason: "low_confidence", queuedAt: "2026-12-10T09:00:00Z" },
  { id: "R2", text: "le marché est loin", reason: "unclear_twice", queuedAt: "2026-12-10T09:05:00Z" },
];

describe("revue humaine", () => {
  const openReviews = async () => {
    renderAdmin();
    fireEvent.click(await screen.findByRole("button", { name: "Vocaux à vérifier" }));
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
    await waitFor(() => expect(calls.some((c) => c.key === "POST /reviews/R2/reject")).toBe(true));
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
    expect((await screen.findByRole("alert")).textContent).toContain("déjà été traité");
  });
});
