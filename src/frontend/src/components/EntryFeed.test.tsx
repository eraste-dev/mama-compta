// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import type { Entry } from "../types/api";
import { EntryFeed } from "./EntryFeed";

const entry = (id: string, kind: Entry["kind"], label: string): Entry => ({
  id, kind, amount: 5000, label, recordedAt: "2026-12-10T08:00:00Z",
  occurredOn: "", estimated: false, pending: false, counterparty: "", left: 0,
});
const entries = [entry("1", "sale", "riz"), entry("2", "purchase", "huile")];

afterEach(cleanup);

describe("EntryFeed (FR-009)", () => {
  it("montre toutes les opérations au départ", () => {
    render(<EntryFeed entries={entries} />);
    expect(screen.getByText("riz")).toBeTruthy();
    expect(screen.getByText("huile")).toBeTruthy();
  });

  it("filtre sur les entrées puis sur les sorties", () => {
    render(<EntryFeed entries={entries} />);
    fireEvent.click(screen.getByRole("button", { name: "Entrées" }));
    expect(screen.getByText("riz")).toBeTruthy();
    expect(screen.queryByText("huile")).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Sorties" }));
    expect(screen.getByText("huile")).toBeTruthy();
    expect(screen.queryByText("riz")).toBeNull();
  });

  it("écrit le signe du montant : plus pour une entrée, moins pour une sortie", () => {
    render(<EntryFeed entries={entries} />);
    expect(screen.getByText("+5 000 F")).toBeTruthy();
    expect(screen.getByText("−5 000 F")).toBeTruthy();
  });
});
