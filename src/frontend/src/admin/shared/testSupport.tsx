// Support commun des tests du back-office : faux serveur, rendu et jeux de données.
import { ThemeProvider } from "@mui/material/styles";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { render, screen } from "@testing-library/react";
import { ConfirmProvider } from "material-ui-confirm";
import { SnackbarProvider } from "notistack";
import { MemoryRouter } from "react-router";
import { vi } from "vitest";
import { AdminApp } from "../AdminApp";
import { adminTheme } from "../theme/adminTheme";

const model = (id: string, name: string, extra: object = {}) => ({
  id, name, kind: "text", reasoningEffort: "", testedAt: null, latencyMs: 0, testFresh: false, ...extra,
});
const aiProvider = (id: string, name: string, models: object[], extra: object = {}) => ({
  id, name, type: "openai_compatible", baseUrl: `http://${name}/v1`, host: name, apiKeyEnv: "",
  keyMissing: false, hasKey: false, externalData: false, models, ...extra,
});
/** Configuration d'IA fictive : un fournisseur local testé et un en ligne pas testé. */
export const aiView = (tested: string | null = "2026-12-10T08:00:00Z", keyStorage = true) => ({
  keyStorage,
  providers: [
    aiProvider("p1", "local", [model("m1", "qwen-test", { testedAt: tested, testFresh: tested !== null })]),
    aiProvider("p2", "online", [model("m2", "gros-modele")], { externalData: true, apiKeyEnv: "LLM_KEY", hasKey: true }),
  ],
  types: [
    { id: "ollama", label: "Ollama (local)", baseUrl: "http://host.docker.internal:11434/v1", apiKeyEnv: "", externalData: false },
    { id: "generic", label: "Serveur compatible OpenAI (générique)", baseUrl: "", apiKeyEnv: "", externalData: false },
  ],
  actions: [
    { action: "understanding", kind: "text", localOnly: false,
      chain: [{ modelId: "m1", modelName: "qwen-test", providerName: "local", externalData: false }] },
    { action: "chat", kind: "text", localOnly: true, chain: [] },
    { action: "help", kind: "embedding", localOnly: true, chain: [] },
    { action: "transcription", kind: "speech", localOnly: false, chain: [] },
  ],
});

type Handler = (init?: RequestInit) => Response | Promise<Response>;

/** Faux serveur : une réponse par « METHODE chemin ». Le reste répond 404. */
export function stubServer(routes: Record<string, Handler>) {
  const calls: Array<{ key: string; body: unknown }> = [];
  vi.stubGlobal("fetch", vi.fn(async (url: string, init?: RequestInit) => {
    const key = `${init?.method ?? "GET"} ${url.replace("/api/admin", "")}`;
    calls.push({ key, body: init?.body ? JSON.parse(String(init.body)) : undefined });
    return routes[key]?.(init) ?? Response.json({ error: "absent" }, { status: 404 });
  }));
  return calls;
}

/** jsdom n'a pas ResizeObserver, que la grille de données utilise. */
class FakeResizeObserver {
  observe() {}
  unobserve() {}
  disconnect() {}
}

export function renderAdmin(path = "/fournisseurs") {
  vi.stubGlobal("ResizeObserver", FakeResizeObserver);
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <ThemeProvider theme={adminTheme} defaultMode="light">
      <QueryClientProvider client={client}>
        <SnackbarProvider><ConfirmProvider>
          <MemoryRouter initialEntries={[path]}><AdminApp /></MemoryRouter>
        </ConfirmProvider></SnackbarProvider>
      </QueryClientProvider>
    </ThemeProvider>,
  );
}

export const signedIn = { "GET /session": () => Response.json({ actor: "admin" }) };
/** Ligne de la grille qui porte ce texte. */
export const row = (name: string) => screen.getByText(name).closest("[role=row]") as HTMLElement;

/** À appeler dans afterEach : nettoie le DOM et retire le faux serveur. */
export function resetAdminTests() {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
}
