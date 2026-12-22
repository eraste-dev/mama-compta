// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { AccountDialog } from "./AccountDialog";

const answer = (body: unknown, status: number) =>
  Promise.resolve(new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } }));

const show = () =>
  render(
    <QueryClientProvider client={new QueryClient()}>
      <AccountDialog isOpen onClose={() => undefined} />
    </QueryClientProvider>,
  );

const openCreation = () => fireEvent.click(screen.getByRole("button", { name: /en créer un/ }));

const fill = (phone: string, password: string) => {
  fireEvent.change(screen.getByLabelText("Numéro de téléphone"), { target: { value: phone } });
  fireEvent.change(screen.getByLabelText("Mot de passe"), { target: { value: password } });
};

describe("Mon compte (FR-037)", () => {
  beforeEach(() => window.localStorage.clear());
  afterEach(() => {
    cleanup();
    vi.unstubAllGlobals();
  });

  it("propose d'abord la connexion, sans onglets", () => {
    show();
    expect(screen.getByRole("button", { name: "Me connecter" })).toBeTruthy();
    expect(screen.queryByRole("tab")).toBeNull();
    openCreation();
    expect(screen.getByRole("button", { name: "Créer le compte" })).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: /me connecter$/ }));
    expect(screen.getByRole("button", { name: "Me connecter" })).toBeTruthy();
  });

  it("montre Google et Facebook grisés, sans rien envoyer", () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    show();
    for (const name of ["Continuer avec Google", "Continuer avec Facebook"]) {
      expect((screen.getByRole("button", { name }) as HTMLButtonElement).disabled).toBe(true);
    }
    expect(screen.getByText("Bientôt disponible")).toBeTruthy();
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("se ferme par la croix", () => {
    const onClose = vi.fn();
    render(
      <QueryClientProvider client={new QueryClient()}>
        <AccountDialog isOpen onClose={onClose} />
      </QueryClientProvider>,
    );
    fireEvent.click(screen.getByRole("button", { name: "Fermer" }));
    expect(onClose).toHaveBeenCalled();
  });

  it("crée le compte, le retient et le dit", async () => {
    vi.stubGlobal("fetch", vi.fn(() => answer({ ok: true }, 201)));
    show();
    openCreation();
    fill("07 00 00 00 01", "un-mot-de-passe");
    fireEvent.click(screen.getByRole("button", { name: "Créer le compte" }));
    expect(await screen.findByText(/Votre compte est créé/)).toBeTruthy();
    expect(window.localStorage.getItem("mc.account")).toBe("1");
  });

  it("explique un numéro déjà utilisé, sans rien retenir", async () => {
    vi.stubGlobal("fetch", vi.fn(() => answer({ error: "taken" }, 409)));
    show();
    openCreation();
    fill("0700000001", "un-mot-de-passe");
    fireEvent.click(screen.getByRole("button", { name: "Créer le compte" }));
    expect(await screen.findByText(/a déjà un compte/)).toBeTruthy();
    expect(window.localStorage.getItem("mc.account")).toBeNull();
  });

  it("n'envoie rien tant qu'un champ est vide", () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    show();
    openCreation();
    fill("0700000001", "");
    expect((screen.getByRole("button", { name: "Créer le compte" }) as HTMLButtonElement).disabled).toBe(true);
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("dit la même phrase pour un mauvais mot de passe en se connectant", async () => {
    vi.stubGlobal("fetch", vi.fn(() => answer({ error: "bad_credentials" }, 401)));
    show();
    fill("0700000001", "mauvais");
    fireEvent.click(screen.getByRole("button", { name: "Me connecter" }));
    await waitFor(() => expect(screen.getByText("Numéro ou mot de passe incorrect.")).toBeTruthy());
  });

  it("propose de se déconnecter quand un compte est actif", () => {
    window.localStorage.setItem("mc.account", "1");
    show();
    expect(screen.getByText("Votre compte est actif sur cet appareil.")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Me déconnecter" })).toBeTruthy();
  });
});
