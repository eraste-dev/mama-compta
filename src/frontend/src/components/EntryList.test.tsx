// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import type { Entry } from "../types/api";
import { EntryList } from "./EntryList";

const base: Entry = {
  id: "1", kind: "sale", amount: 45000, label: "riz", recordedAt: "2026-12-10T08:00:00Z",
  occurredOn: "2026-12-10", estimated: false, pending: false, counterparty: "", left: 0,
};

afterEach(cleanup);

describe("EntryList", () => {
  it("dit le crédit, la personne et le reste à encaisser (FR-034)", () => {
    render(<EntryList entries={[{ ...base, pending: true, counterparty: "Awa", left: 30000 }]} />);
    expect(screen.getByText("Awa")).toBeTruthy();
    expect(screen.getByText("À encaisser : 30 000 F")).toBeTruthy();
  });

  it("dit « à payer » pour un achat à crédit", () => {
    render(<EntryList entries={[{ ...base, kind: "purchase", pending: true, left: 12000 }]} />);
    expect(screen.getByText("À payer : 12 000 F")).toBeTruthy();
  });

  it("marque une estimation (FR-033)", () => {
    render(<EntryList entries={[{ ...base, estimated: true }]} />);
    expect(screen.getByText("Estimation")).toBeTruthy();
  });

  it("montre le jour seulement s'il n'est pas celui de l'enregistrement", () => {
    render(<EntryList entries={[{ ...base, occurredOn: "2026-12-09" }]} />);
    expect(screen.getByText("9 décembre")).toBeTruthy();
    cleanup();
    render(<EntryList entries={[base]} />);
    expect(screen.queryByText("10 décembre")).toBeNull();
  });

  it("ne dit rien de plus pour un crédit entièrement réglé", () => {
    render(<EntryList entries={[{ ...base, pending: true, left: 0 }]} />);
    expect(screen.queryByText(/À encaisser/)).toBeNull();
  });
});
