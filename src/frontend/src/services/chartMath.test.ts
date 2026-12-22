import { describe, expect, it } from "vitest";
import { barShares, flowShares } from "./chartMath";

describe("parts des graphiques (FR-011)", () => {
  it("coupe l'anneau entre ce qui est sorti et ce qui reste", () => {
    expect(flowShares(100000, 25000)).toEqual({ out: 0.25, kept: 0.75 });
  });

  it("remplit l'anneau de sorties quand on a plus sorti qu'entré", () => {
    expect(flowShares(50000, 80000)).toEqual({ out: 1, kept: 0 });
  });

  it("laisse l'anneau vide quand rien n'est noté", () => {
    expect(flowShares(0, 0)).toEqual({ out: 0, kept: 0 });
  });

  it("donne 1 à la plus grande barre et des parts aux autres", () => {
    expect(barShares([40000, 10000, 0])).toEqual([1, 0.25, 0]);
  });

  it("ne dessine aucune barre sans valeur positive", () => {
    expect(barShares([])).toEqual([]);
    expect(barShares([0, -5])).toEqual([0, 0]);
  });
});
