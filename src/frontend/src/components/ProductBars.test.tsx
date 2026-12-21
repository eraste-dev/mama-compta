// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { MerchantContext } from "./MerchantProvider";
import { ProductBars } from "./ProductBars";

const renderBars = () =>
  render(
    <MerchantContext.Provider value="m1">
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <ProductBars />
      </QueryClientProvider>
    </MerchantContext.Provider>,
  );

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const report = {
  period: "month", hasData: true, sales: 103000, purchases: 60000, expenses: 0, result: 43000, observations: [],
  products: [
    { label: "piment", sales: 3000, purchases: 0, margin: 0, marginKnown: false },
    { label: "riz", sales: 100000, purchases: 60000, margin: 40000, marginKnown: true },
  ],
};

describe("ProductBars (FR-041)", () => {
  it("classe les produits du plus vendu au moins vendu, avec la marge ou son absence", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => Response.json(report)));
    renderBars();
    const items = await screen.findAllByRole("listitem");
    expect(items[0].textContent).toContain("riz");
    expect(items[0].textContent).toContain("100 000 F");
    expect(items[0].textContent).toContain("Marge 40 000 F");
    expect(items[1].textContent).toContain("marge inconnue");
  });

  it("n'affiche rien sans produit", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => Response.json({ ...report, products: [] })));
    const { container } = renderBars();
    await new Promise((r) => setTimeout(r, 20));
    expect(container.textContent).toBe("");
  });
});
