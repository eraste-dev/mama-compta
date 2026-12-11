// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import type { Journal } from "../types/api";
import { Results } from "./Results";

const none = { net: 0, hasData: false };
const journal: Journal = { entries: [], day: none, week: none, month: none, toCollect: 0, toPay: 0 };

afterEach(cleanup);

describe("Results", () => {
  it("dit à part ce qui reste à encaisser et à payer (FR-034)", () => {
    render(<Results journal={{ ...journal, toCollect: 45000, toPay: 12000 }} />);
    expect(screen.getByText("On vous doit")).toBeTruthy();
    expect(screen.getByText("45 000 F")).toBeTruthy();
    expect(screen.getByText("Vous devez")).toBeTruthy();
  });

  it("ne dit rien quand rien n'est dû", () => {
    render(<Results journal={journal} />);
    expect(screen.queryByText("On vous doit")).toBeNull();
  });
});
