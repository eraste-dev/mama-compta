import { describe, expect, it } from "vitest";
import { defaultEffort } from "./defaultEffort";

describe("defaultEffort", () => {
  it("propose none à un modèle de dialogue local", () => expect(defaultEffort("text", true)).toBe("none"));
  it("ne propose rien à un fournisseur en ligne : certains refusent none", () => expect(defaultEffort("text", false)).toBe(""));
  it("ne propose rien aux vecteurs ni à la voix", () => {
    expect(defaultEffort("embedding", true)).toBe("");
    expect(defaultEffort("speech", true)).toBe("");
  });
});
