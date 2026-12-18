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

export const provider = (name: string, extra: object = {}) => ({
  name, model: "m", host: "h", externalData: false, keyMissing: false, active: false, testedAt: null, ...extra,
});
export const roles = (tested: string | null = null) => [
  { role: "llm", active: "rules", providers: [provider("rules", { active: true }), provider("local", { testedAt: tested }),
    provider("online", { externalData: true, testedAt: tested }), provider("nokey", { keyMissing: true })] },
  { role: "stt", active: "whisper", providers: [provider("rules"), provider("whisper", { active: true })] },
];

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
