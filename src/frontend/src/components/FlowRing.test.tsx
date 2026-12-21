// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { FlowRing } from "./FlowRing";
import { MerchantContext } from "./MerchantProvider";

const renderRing = () =>
  render(
    <MerchantContext.Provider value="m1">
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
        <FlowRing />
      </QueryClientProvider>
    </MerchantContext.Provider>,
  );

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const report = { period: "month", hasData: true, sales: 120000, purchases: 84000, expenses: 5000, result: 31000, products: [], observations: [] };

describe("FlowRing (FR-011, FR-040)", () => {
  it("dit en phrase ce qui est entré et sorti, et montre le résultat au centre", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => Response.json(report)));
    renderRing();
    expect(await screen.findByText("Sur 120 000 F entrés, 89 000 F sont sortis.")).toBeTruthy();
    expect(screen.getByText("31 000 F")).toBeTruthy();
    expect(screen.getByRole("img", { name: /89 000 F sont sortis/ })).toBeTruthy();
  });

  it("n'affiche rien sans donnée", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => Response.json({ ...report, hasData: false })));
    const { container } = renderRing();
    await new Promise((r) => setTimeout(r, 20));
    expect(container.textContent).toBe("");
  });
});
