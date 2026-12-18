// @vitest-environment jsdom
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { DEMO_MERCHANT } from "../constants/texts";
import { adoptMerchantId, ensureMerchantId, forgetMerchantId, hasAccount, markAccount, storedMerchantId } from "./identity";

const answer = (body: unknown, status = 201) =>
  Promise.resolve(new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } }));

describe("identité sans compte (ADR-006)", () => {
  beforeEach(() => window.localStorage.clear());
  afterEach(() => vi.unstubAllGlobals());

  it("demande un identifiant au serveur la première fois et le garde", async () => {
    const fetchMock = vi.fn(() => answer({ merchantId: "abc123" }));
    vi.stubGlobal("fetch", fetchMock);

    expect(await ensureMerchantId()).toBe("abc123");

    expect(storedMerchantId()).toBe("abc123");
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it("réutilise l'identifiant gardé sans rappeler le serveur", async () => {
    window.localStorage.setItem("mc.merchantId", "deja-la");
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);

    expect(await ensureMerchantId()).toBe("deja-la");

    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("ignore un identifiant gardé mal formé", async () => {
    window.localStorage.setItem("mc.merchantId", "../etc/passwd");
    vi.stubGlobal("fetch", vi.fn(() => answer({ merchantId: "neuf" })));

    expect(await ensureMerchantId()).toBe("neuf");
  });

  it("retombe sur la commerçante fictive sans rien garder si le serveur est injoignable", async () => {
    vi.stubGlobal("fetch", vi.fn(() => Promise.reject(new Error("réseau"))));

    expect(await ensureMerchantId()).toBe(DEMO_MERCHANT);

    expect(storedMerchantId()).toBeNull();
  });

  it("oublie l'identifiant sur demande", () => {
    window.localStorage.setItem("mc.merchantId", "abc");
    forgetMerchantId();
    expect(storedMerchantId()).toBeNull();
  });
});

describe("compte facultatif (FR-037)", () => {
  beforeEach(() => window.localStorage.clear());

  it("adopte l'identifiant retrouvé par une connexion", () => {
    expect(adoptMerchantId("retrouve-1")).toBe(true);
    expect(storedMerchantId()).toBe("retrouve-1");
  });

  it("refuse d'adopter un identifiant mal formé", () => {
    expect(adoptMerchantId("../../x")).toBe(false);
    expect(storedMerchantId()).toBeNull();
  });

  it("se souvient d'un compte, et l'oublie avec l'identifiant à la déconnexion", () => {
    markAccount();
    expect(hasAccount()).toBe(true);
    forgetMerchantId();
    expect(hasAccount()).toBe(false);
  });
});
