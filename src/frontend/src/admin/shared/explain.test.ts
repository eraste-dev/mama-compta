import { describe, expect, it } from "vitest";
import { ADMIN } from "../../constants/texts";
import { AdminError } from "../../services/adminApi";
import { explain } from "./explain";

describe("explain", () => {
  it("dit la session expirée quand le serveur répond 401", () => {
    expect(explain(new AdminError(401, "x"))).toBe(ADMIN.errors.session);
  });
  it("donne la phrase connue d'un code d'erreur", () => {
    expect(explain(new AdminError(409, "already_done"))).toBe(ADMIN.errors.already_done);
  });
  it("reste générique pour un code inconnu ou une erreur quelconque", () => {
    expect(explain(new AdminError(500, "boum"))).toBe(ADMIN.errors.generic);
    expect(explain(new Error("réseau"))).toBe(ADMIN.errors.generic);
  });
});
