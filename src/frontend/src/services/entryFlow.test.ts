import { describe, expect, it } from "vitest";
import type { Entry } from "../types/api";
import { directionOf, filterEntries } from "./entryFlow";

const entry = (id: string, kind: Entry["kind"]): Entry => ({
  id, kind, amount: 1000, label: "x", recordedAt: "2026-12-10T08:00:00Z",
  occurredOn: "", estimated: false, pending: false, counterparty: "", left: 0,
});
const all = [entry("a", "sale"), entry("b", "purchase"), entry("c", "business_expense"), entry("d", "personal_expense"), entry("e", "savings")];

describe("sens des opérations (FR-009)", () => {
  it("dit qu'une vente entre, qu'achats et dépenses sortent, que l'épargne est à part", () => {
    expect(directionOf("sale")).toBe("in");
    expect(directionOf("purchase")).toBe("out");
    expect(directionOf("business_expense")).toBe("out");
    expect(directionOf("personal_expense")).toBe("out");
    expect(directionOf("savings")).toBe("aside");
  });

  it("garde tout avec « toutes », épargne comprise", () => {
    expect(filterEntries(all, "all").map((e) => e.id)).toEqual(["a", "b", "c", "d", "e"]);
  });

  it("ne garde que les entrées, ou que les sorties", () => {
    expect(filterEntries(all, "in").map((e) => e.id)).toEqual(["a"]);
    expect(filterEntries(all, "out").map((e) => e.id)).toEqual(["b", "c", "d"]);
  });

  it("ne modifie pas la liste reçue", () => {
    const copy = [...all];
    filterEntries(all, "in");
    expect(all).toEqual(copy);
  });
});
