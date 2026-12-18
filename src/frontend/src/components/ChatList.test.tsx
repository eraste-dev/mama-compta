// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { MerchantContext } from "./MerchantProvider";
import { ChatList } from "./ChatList";

const chats = [
  { id: "chat-0001", title: "Marché du lundi", pinned: true, updatedAt: "2026-12-18T09:00:00Z" },
  { id: "chat-0002", title: "Vente de riz", pinned: false, updatedAt: "2026-12-17T09:00:00Z" },
];

const calls = () => (fetch as unknown as ReturnType<typeof vi.fn>).mock.calls as [string, RequestInit?][];

const show = (onBeforeDelete = vi.fn(async () => undefined), onOpen = vi.fn()) => {
  render(
    <MerchantContext.Provider value="m1">
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <ChatList activeId="chat-0002" onOpen={onOpen} onBeforeDelete={onBeforeDelete} />
      </QueryClientProvider>
    </MerchantContext.Provider>,
  );
  return { onOpen, onBeforeDelete };
};

describe("Gestion des conversations (FR-039)", () => {
  beforeEach(() => {
    vi.stubGlobal("fetch", vi.fn(async (_url: string, init?: RequestInit) =>
      init?.method === "PATCH" || init?.method === "DELETE" ? new Response(null, { status: 204 }) : Response.json({ chats })));
  });
  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
  });

  it("affiche les conversations et ouvre celle qu'on choisit", async () => {
    const { onOpen } = show();
    fireEvent.click(await screen.findByText("Marché du lundi"));
    expect(onOpen).toHaveBeenCalledWith("chat-0001");
  });

  it("ouvrir le menu n'ouvre pas la conversation, et « Épingler » envoie la demande", async () => {
    const { onOpen } = show();
    await screen.findByText("Vente de riz");
    fireEvent.click(screen.getAllByRole("button", { name: "Options de la conversation" })[1]);
    fireEvent.click(await screen.findByRole("menuitem", { name: "Épingler" }));
    await waitFor(() => expect(calls().some(([url, init]) => url.endsWith("/chats/chat-0002") && init?.method === "PATCH")).toBe(true));
    expect(JSON.parse(String(calls().find(([, init]) => init?.method === "PATCH")?.[1]?.body))).toEqual({ pinned: true });
    expect(onOpen).not.toHaveBeenCalled();
  });

  it("renomme avec un titre valide et refuse un titre vide", async () => {
    show();
    await screen.findByText("Vente de riz");
    fireEvent.click(screen.getAllByRole("button", { name: "Options de la conversation" })[1]);
    fireEvent.click(await screen.findByRole("menuitem", { name: "Renommer" }));
    const field = await screen.findByLabelText("Titre");
    fireEvent.change(field, { target: { value: "  " } });
    expect((screen.getByRole("button", { name: "Enregistrer" }) as HTMLButtonElement).disabled).toBe(true);
    fireEvent.change(field, { target: { value: "Marché" } });
    fireEvent.click(screen.getByRole("button", { name: "Enregistrer" }));
    await waitFor(() => expect(JSON.parse(String(calls().find(([, init]) => init?.method === "PATCH")?.[1]?.body))).toEqual({ title: "Marché" }));
  });

  it("ne supprime qu'après confirmation, et referme d'abord la discussion affichée", async () => {
    const { onBeforeDelete } = show();
    await screen.findByText("Vente de riz");
    fireEvent.click(screen.getAllByRole("button", { name: "Options de la conversation" })[1]);
    fireEvent.click(await screen.findByRole("menuitem", { name: "Supprimer" }));
    expect(calls().some(([, init]) => init?.method === "DELETE")).toBe(false);
    expect(screen.getByText(/restent dans votre journal/)).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Supprimer" }));

    await waitFor(() => expect(calls().some(([url, init]) => url.endsWith("/chats/chat-0002") && init?.method === "DELETE")).toBe(true));
    expect(onBeforeDelete).toHaveBeenCalledWith("chat-0002");
  });

  it("dit qu'il n'y a rien quand la liste est vide", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => Response.json({ chats: [] })));
    show();
    expect(await screen.findByText("Aucune conversation pour l'instant.")).toBeTruthy();
  });
});
