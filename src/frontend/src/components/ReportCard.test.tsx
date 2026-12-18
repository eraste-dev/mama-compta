// @vitest-environment jsdom
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import { MerchantContext } from "./MerchantProvider";
import { ReportCard } from "./ReportCard";

const renderWithProviders = (ui: React.ReactElement) =>
  render(
    <MerchantContext.Provider value="m1">
      <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>{ui}</QueryClientProvider>
    </MerchantContext.Provider>,
  );

afterEach(() => {
  cleanup();
  vi.unstubAllGlobals();
});

const report = {
  period: "month", hasData: true, sales: 120000, purchases: 84000, expenses: 5000, result: 31000,
  products: [
    { label: "riz", sales: 100000, purchases: 60000, margin: 40000, marginKnown: true },
    { label: "piment", sales: 3000, purchases: 0, margin: 0, marginKnown: false },
  ],
  observations: ["Ce mois-ci, poisson a coûté 4 000 francs de plus qu'il n'a rapporté."],
};

describe("rapport d'activité (FR-040, FR-041, FR-022)", () => {
  it("montre les chiffres, la marge inconnue, une observation et le téléchargement", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => Response.json(report)));
    renderWithProviders(<ReportCard />);
    expect(await screen.findByText(/Résultat/)).toBeTruthy();
    expect(screen.getByText(/marge inconnue/)).toBeTruthy();
    expect(screen.getByText(/poisson a coûté/)).toBeTruthy();
    const link = screen.getByRole("link", { name: /Télécharger le journal/ });
    expect(link.getAttribute("href")).toContain("/export.csv?period=month");
    expect(screen.getByRole("link", { name: /Télécharger le rapport/ }).getAttribute("href")).toContain("/export.pdf?period=month");
    expect(screen.getByText(/non audités/)).toBeTruthy();
  });

  it("dit qu'il n'y a rien de noté sans inventer de chiffre", async () => {
    vi.stubGlobal("fetch", vi.fn(async () => Response.json({ ...report, hasData: false, products: [], observations: [] })));
    renderWithProviders(<ReportCard />);
    expect(await screen.findByText("Rien de noté sur cette période.")).toBeTruthy();
    expect(screen.queryByText(/Ventes/)).toBeNull();
  });
});
