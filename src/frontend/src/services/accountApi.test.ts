import { afterEach, describe, expect, it, vi } from "vitest";
import { AccountError, createAccount, signIn } from "./accountApi";

const answer = (body: unknown, status: number) =>
  Promise.resolve(new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } }));

describe("compte facultatif (FR-037)", () => {
  afterEach(() => vi.unstubAllGlobals());

  it("envoie le numéro et le mot de passe en JSON", async () => {
    const fetchMock = vi.fn(() => answer({ ok: true }, 201));
    vi.stubGlobal("fetch", fetchMock);
    await createAccount("m1", "0700000001", "un-mot-de-passe");
    const [url, init] = fetchMock.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe("/api/accounts");
    expect((init.headers as Record<string, string>)["Content-Type"]).toBe("application/json");
    expect(JSON.parse(String(init.body))).toEqual({ merchantId: "m1", phone: "0700000001", password: "un-mot-de-passe" });
  });

  it("retourne l'identifiant d'une connexion réussie", async () => {
    vi.stubGlobal("fetch", vi.fn(() => answer({ merchantId: "retrouve-1" }, 200)));
    expect(await signIn("0700000001", "x")).toBe("retrouve-1");
  });

  it("traduit un refus connu en code court", async () => {
    vi.stubGlobal("fetch", vi.fn(() => answer({ error: "taken" }, 409)));
    await expect(createAccount("m1", "0700000001", "x")).rejects.toMatchObject({ code: "taken" });
  });

  it("range un refus inattendu sous « unknown », sans texte du serveur", async () => {
    vi.stubGlobal("fetch", vi.fn(() => answer({ error: "boum interne" }, 500)));
    const error = await signIn("0700000001", "x").catch((e: unknown) => e);
    expect(error).toBeInstanceOf(AccountError);
    expect((error as AccountError).code).toBe("unknown");
  });

  it("refuse un identifiant mal formé renvoyé par le serveur", async () => {
    vi.stubGlobal("fetch", vi.fn(() => answer({ merchantId: "../x" }, 200)));
    await expect(signIn("0700000001", "x")).rejects.toThrow();
  });
});
