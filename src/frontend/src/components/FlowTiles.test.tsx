// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { FlowTiles } from "./FlowTiles";
import { MerchantContext } from "./MerchantProvider";

const renderTiles = () =>
  render(
    <MerchantContext.Provider value="m1">
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <FlowTiles />
      </QueryClientProvider>
    </MerchantContext.Provider>,
  );

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const report = { period: "month", hasData: true, sales: 120000, purchases: 84000, expenses: 5000, result: 31000, products: [], observations: [] };

describe("FlowTiles (FR-011, FR-040)", () => {
  it("montre les entrées et les sorties du mois, chiffres du serveur", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => Response.json(report)));
    renderTiles();
    expect(await screen.findByText("120 000 F")).toBeTruthy();
    expect(screen.getByText("89 000 F")).toBeTruthy();
    expect(screen.getByText("Entrées")).toBeTruthy();
    expect(screen.getByText("Sorties")).toBeTruthy();
  });

  it("n'affiche rien quand rien n'est noté sur le mois", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => Response.json({ ...report, hasData: false })));
    const { container } = renderTiles();
    await new Promise((r) => setTimeout(r, 20));
    expect(container.textContent).toBe("");
  });
});
