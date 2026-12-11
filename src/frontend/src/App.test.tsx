// @vitest-environment jsdom
import { ThemeProvider } from "@mui/material/styles";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { App } from "./App";
import { appTheme } from "./theme/app-theme";

const none = { net: 0, hasData: false };
const journal = { entries: [], day: none, week: none, month: none };
const proposal = {
  reply: "Vous confirmez ?",
  expects: "yes_no",
  proposal: { kind: "sale", amount: 65000 },
};

function renderApp() {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <ThemeProvider theme={appTheme}>
      <QueryClientProvider client={client}>
        <App />
      </QueryClientProvider>
    </ThemeProvider>,
  );
}

const stubApi = (message: () => Response) =>
  vi.stubGlobal(
    "fetch",
    vi.fn(async (url: string) => (url === "/api/messages" ? message() : Response.json(journal))),
  );

function type(text: string) {
  const write = screen.queryByRole("button", { name: "Écrire" });
  if (write) fireEvent.click(write);
  const input = screen.getByLabelText<HTMLInputElement>("Écrivez la phrase");
  fireEvent.change(input, { target: { value: text } });
  fireEvent.click(screen.getByLabelText("Envoyer"));
  return input;
}

// SimpleBar observe la taille des zones ; jsdom ne sait pas le faire.
globalThis.ResizeObserver ??= class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

afterEach(() => {
  cleanup();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  localStorage.clear();
});

describe("conversation", () => {
  it("accueille par une grande question", () => {
    stubApi(() => Response.json(proposal));
    renderApp();
    const title = screen.getByRole("heading", { level: 2, name: /Qu'avez-vous vendu\s+aujourd'hui/ });
    expect(title).toBeTruthy();
  });

  it("met le micro en avant et ne montre le clavier que sur demande", () => {
    stubApi(() => Response.json(proposal));
    renderApp();
    expect(screen.getByRole("button", { name: "Parler" })).toBeTruthy();
    expect(screen.queryByLabelText("Écrivez la phrase")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Écrire" }));
    expect(screen.getByLabelText("Écrivez la phrase")).toBeTruthy();
    // L'orbe de l'accueil et le micro de la saisie restent tous deux disponibles.
    expect(screen.getAllByRole("button", { name: "Parler" }).length).toBeGreaterThan(0);
  });

  it("propose Oui et Non seulement quand une confirmation est attendue (FR-007)", async () => {
    stubApi(() => Response.json(proposal));
    renderApp();
    expect(screen.queryByRole("button", { name: "Oui" })).toBeNull();
    type("j'ai vendu pour 65 000");
    expect(await screen.findByRole("button", { name: "Oui" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Non" })).toBeTruthy();
    expect(screen.getByText("Vente")).toBeTruthy();
  });

  it("reste affichée quand le défilement retourne une promesse, comme les navigateurs récents", async () => {
    Element.prototype.scrollIntoView = (() => Promise.resolve()) as () => void;
    stubApi(() => Response.json(proposal));
    renderApp();
    type("j'ai vendu pour 65 000");
    expect(await screen.findByText("Vous confirmez ?")).toBeTruthy();
    Reflect.deleteProperty(Element.prototype, "scrollIntoView");
  });

  it("envoie la phrase d'exemple de la carte choisie", async () => {
    stubApi(() => Response.json(proposal));
    renderApp();
    fireEvent.click(screen.getByRole("button", { name: "Essayer : Une vente" }));
    expect(await screen.findByText("j'ai vendu 3 sacs de riz à 75 000")).toBeTruthy();
  });

  it("garde la discussion visible pendant l'écoute", async () => {
    vi.spyOn(console, "warn").mockImplementation(() => {});
    stubApi(() => Response.json(proposal));
    renderApp();
    type("j'ai vendu pour 65 000");
    await screen.findByText("Vous confirmez ?");
    fireEvent.click(screen.getByRole("button", { name: "Parler" }));
    expect(screen.getByText("Parlez normalement")).toBeTruthy();
    expect(screen.getByText("Vous confirmez ?")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Oui" })).toBeTruthy();
  });

  it("laisse refuser la question « mille ou francs ? » (FR-005)", async () => {
    const sent: string[] = [];
    vi.stubGlobal("fetch", vi.fn(async (url: string, init?: RequestInit) => {
      if (url !== "/api/messages") return Response.json(journal);
      sent.push((JSON.parse(String(init?.body)) as { text: string }).text);
      return Response.json({ reply: "75 mille ou 75 francs ?", expects: "scale", proposal: null });
    }));
    renderApp();
    type("j'ai vendu 75");
    fireEvent.click(await screen.findByRole("button", { name: "Non" }));
    await vi.waitFor(() => expect(sent).toEqual(["j'ai vendu 75", "non"]));
  });

  it("signale l'échec et garde la saisie", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    stubApi(() => new Response("", { status: 500 }));
    renderApp();
    const input = type("j'ai vendu");
    expect(await screen.findByRole("alert")).toBeTruthy();
    expect(input.value).toBe("j'ai vendu");
  });
});

describe("navigation", () => {
  it("répond « non » à toute question en attente, même sans montant (FR-019)", async () => {
    const sent: string[] = [];
    const erase = { reply: "Voulez-vous effacer ?", expects: "yes_no", proposal: null };
    vi.stubGlobal("fetch", vi.fn(async (url: string, init?: RequestInit) => {
      if (url !== "/api/messages") return Response.json(journal);
      sent.push((JSON.parse(String(init?.body)) as { text: string }).text);
      return Response.json(erase);
    }));
    renderApp();
    type("effacez mes données");
    await screen.findByRole("button", { name: "Oui" });
    fireEvent.click(screen.getByRole("button", { name: "Ouvrir le menu" }));
    fireEvent.click(screen.getByRole("button", { name: "Nouvelle conversation" }));
    await vi.waitFor(() => expect(sent).toEqual(["effacez mes données", "non"]));
  });

  it("cherche une opération notée dans une fenêtre", async () => {
    const entry = (id: string, label: string) => ({ id, kind: "sale", amount: 500, label, recordedAt: "x" });
    const filled = { ...journal, entries: [entry("1", "riz"), entry("2", "huile")] };
    vi.stubGlobal("fetch", vi.fn(async () => Response.json(filled)));
    renderApp();
    fireEvent.click(screen.getByRole("button", { name: "Ouvrir le menu" }));
    fireEvent.click(screen.getByRole("button", { name: "Rechercher" }));
    const dialog = screen.getByRole("dialog", { name: "Rechercher" });
    expect(await within(dialog).findByText("riz")).toBeTruthy();
    fireEvent.change(within(dialog).getByLabelText("Rechercher"), { target: { value: "hui" } });
    expect(within(dialog).queryByText("riz")).toBeNull();
    expect(within(dialog).getByText("huile")).toBeTruthy();
  });

  it("sur ordinateur, reste ouvert après un choix puis se réduit en icônes", () => {
    vi.stubGlobal("matchMedia", (query: string) => ({
      matches: query.includes("min-width"),
      media: query,
      addListener() {},
      removeListener() {},
      addEventListener() {},
      removeEventListener() {},
    }));
    stubApi(() => Response.json(proposal));
    renderApp();
    fireEvent.click(screen.getByRole("button", { name: "Ouvrir le menu" }));
    fireEvent.click(screen.getByRole("button", { name: "Mon suivi" }));
    expect(screen.getByRole("button", { name: "Nouvelle conversation" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Fermer le menu" }));
    expect(screen.queryByText("Récents")).toBeNull();
    for (const name of ["Ouvrir le menu", "Nouvelle conversation", "Rechercher", "Mon suivi"]) {
      expect(screen.getByRole("button", { name })).toBeTruthy();
    }
  });

  it("annule le montant en attente avant une nouvelle conversation (FR-007)", async () => {
    const sent: string[] = [];
    vi.stubGlobal("fetch", vi.fn(async (url: string, init?: RequestInit) => {
      if (url !== "/api/messages") return Response.json(journal);
      sent.push((JSON.parse(String(init?.body)) as { text: string }).text);
      return Response.json(proposal);
    }));
    renderApp();
    type("j'ai vendu pour 65 000");
    await screen.findByRole("button", { name: "Oui" });
    fireEvent.click(screen.getByRole("button", { name: "Ouvrir le menu" }));
    fireEvent.click(screen.getByRole("button", { name: "Nouvelle conversation" }));
    await vi.waitFor(() => expect(screen.queryByRole("button", { name: "Oui", hidden: true })).toBeNull());
    expect(sent).toEqual(["j'ai vendu pour 65 000", "non"]);
  });

  it("ouvre la page des offres, encore vide, puis revient", () => {
    stubApi(() => Response.json(proposal));
    renderApp();
    // Les offres ne sont plus sur l'accueil : on les ouvre depuis le menu.
    fireEvent.click(screen.getByRole("button", { name: "Ouvrir le menu" }));
    fireEvent.click(within(screen.getByRole("presentation")).getByRole("button", { name: "Nos offres" }));
    expect(screen.getByText("Les offres arrivent bientôt.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Retour" }));
    expect(screen.queryByText("Les offres arrivent bientôt.")).toBeNull();
  });

  it("ouvre le tiroir des liens et mène à l'écran choisi", async () => {
    stubApi(() => Response.json(proposal));
    renderApp();
    fireEvent.click(screen.getByRole("button", { name: "Ouvrir le menu" }));
    const drawer = screen.getByRole("presentation");
    fireEvent.click(within(drawer).getByRole("button", { name: "Mon suivi" }));
    expect(await screen.findByRole("button", { name: "Retour" })).toBeTruthy();
    await vi.waitFor(() => expect(screen.queryByRole("presentation")).toBeNull());
  });

  it("coupe le micro quand on ferme l'écran vocal", async () => {
    const stop = vi.fn();
    const getUserMedia = vi.fn(async () => ({ getTracks: () => [{ stop }] }));
    vi.stubGlobal("navigator", { mediaDevices: { getUserMedia } });
    stubApi(() => Response.json(proposal));
    renderApp();
    expect(getUserMedia).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole("button", { name: "Parler" }));
    await vi.waitFor(() => expect(getUserMedia).toHaveBeenCalled());
    await Promise.resolve();
    fireEvent.click(screen.getByRole("button", { name: "Fermer" }));
    await vi.waitFor(() => expect(stop).toHaveBeenCalled());
  });
});

describe("vocal", () => {
  class FakeRecorder {
    mimeType = "audio/webm;codecs=opus";
    state = "inactive";
    ondataavailable: ((event: { data: Blob }) => void) | null = null;
    onstop: (() => void) | null = null;
    start() { this.state = "recording"; }
    pause() { this.state = "paused"; }
    resume() { this.state = "recording"; }
    stop() {
      this.state = "inactive";
      this.ondataavailable?.({ data: new Blob(["son"], { type: this.mimeType }) });
      this.onstop?.();
    }
  }

  function openVoice(transcription: () => Response) {
    const stop = vi.fn();
    vi.stubGlobal("navigator", { mediaDevices: { getUserMedia: async () => ({ getTracks: () => [{ stop }] }) } });
    vi.stubGlobal("MediaRecorder", FakeRecorder);
    const calls = vi.fn(async (url: string, _init?: RequestInit) => {
      if (url === "/api/transcriptions") return transcription();
      return Response.json(url === "/api/messages" ? proposal : journal);
    });
    vi.stubGlobal("fetch", calls);
    renderApp();
    fireEvent.click(screen.getByRole("button", { name: "Parler" }));
    return { calls, stop };
  }

  const sendVoice = async () => fireEvent.click(await screen.findByRole("button", { name: "Envoyer le vocal" }));

  it("envoie le vocal, affiche ce qui a été entendu puis la réponse (FR-001, FR-002)", async () => {
    const { calls, stop } = openVoice(() => Response.json({ text: "J'ai vendu pour 65 000 francs." }));
    await sendVoice();
    expect(await screen.findByText("J'ai vendu pour 65 000 francs.")).toBeTruthy();
    expect(await screen.findByText("Vous confirmez ?")).toBeTruthy();
    const upload = calls.mock.calls.find(([url]) => url === "/api/transcriptions");
    expect(upload?.[1]?.headers).toEqual({ "Content-Type": "audio/webm" });
    expect(stop).toHaveBeenCalled();
  });

  it("transmet le doute de la transcription pour la revue humaine (FR-016)", async () => {
    const { calls } = openVoice(() => Response.json({ text: "j'ai vendu du riz pour cinq mil", doubtful: true }));
    await sendVoice();
    await screen.findByText("Vous confirmez ?");
    const sent = calls.mock.calls.find(([url]) => url === "/api/messages");
    expect(JSON.parse(String(sent?.[1]?.body))).toMatchObject({ text: "j'ai vendu du riz pour cinq mil", doubtful: true });
  });

  it("ne marque pas un message tapé comme douteux (FR-016)", async () => {
    const { calls } = openVoice(() => Response.json({ text: "bonjour" }));
    await sendVoice();
    await screen.findByText("Vous confirmez ?");
    const sent = calls.mock.calls.find(([url]) => url === "/api/messages");
    expect(JSON.parse(String(sent?.[1]?.body)).doubtful).toBe(false);
  });

  it("le dit et n'envoie aucun message quand rien n'est entendu (FR-016)", async () => {
    const { calls } = openVoice(() => Response.json({ text: "" }));
    await sendVoice();
    expect(await screen.findByText("Je n'ai rien entendu. Recommencez.")).toBeTruthy();
    expect(calls.mock.calls.some(([url]) => url === "/api/messages")).toBe(false);
  });

  it("permet de réessayer sans rouvrir l'écoute quand le vocal a échoué (FR-001)", async () => {
    vi.spyOn(console, "error").mockImplementation(() => {});
    let attempt = 0;
    const { calls } = openVoice(() =>
      ++attempt === 1 ? new Response("", { status: 502 }) : Response.json({ text: "J'ai vendu pour 65 000 francs." }));
    await sendVoice();
    expect(await screen.findByText(/La voix ne marche pas/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Réessayer" }));
    expect(await screen.findByText("Parlez normalement")).toBeTruthy();
    await sendVoice();
    expect(await screen.findByText("Vous confirmez ?")).toBeTruthy();
    expect(calls.mock.calls.filter(([url]) => url === "/api/transcriptions")).toHaveLength(2);
  });

  it("prévient par écrit quand l'appareil n'a pas de voix pour répondre (FR-010)", async () => {
    openVoice(() => Response.json({ text: "J'ai vendu pour 65 000 francs." }));
    await sendVoice();
    expect(await screen.findByText(/pas de voix sur cet appareil/)).toBeTruthy();
  });
});

