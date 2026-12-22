import { describe, expect, it } from "vitest";
import type { AiModel, AiProvider } from "../../types/admin";
import { searchModels, sortModels } from "./modelOrder";

const model = (name: string, extra: Partial<AiModel> = {}): AiModel => ({
  id: name, name, kind: "text", reasoningEffort: "", testedAt: null, latencyMs: 0, testFresh: false, createdAt: null, ...extra,
});
const tested = { testedAt: "2026-12-21T10:00:00Z", testFresh: true };
const stale = { testedAt: "2026-12-01T10:00:00Z", testFresh: false };

describe("sortModels", () => {
  it("met les modèles prêts avant ceux au test ancien, puis ceux jamais testés", () => {
    const sorted = sortModels([model("jamais"), model("ancien", stale), model("prêt", tested)]);
    expect(sorted.map((m) => m.name)).toEqual(["prêt", "ancien", "jamais"]);
  });

  it("met les plus récemment ajoutés d'abord dans chaque groupe", () => {
    const sorted = sortModels([
      model("vieux", { ...tested, createdAt: "2026-12-01T00:00:00Z" }),
      model("neuf", { ...tested, createdAt: "2026-12-20T00:00:00Z" }),
      model("neuf-non-testé", { createdAt: "2026-12-21T00:00:00Z" }),
    ]);
    expect(sorted.map((m) => m.name)).toEqual(["neuf", "vieux", "neuf-non-testé"]);
  });

  it("met un modèle sans date après ceux qui en ont, puis par nom", () => {
    const sorted = sortModels([model("b"), model("a"), model("c", { createdAt: "2026-12-01T00:00:00Z" })]);
    expect(sorted.map((m) => m.name)).toEqual(["c", "a", "b"]);
  });

  it("ne modifie pas la liste d'origine", () => {
    const original = [model("jamais"), model("prêt", tested)];
    sortModels(original);
    expect(original.map((m) => m.name)).toEqual(["jamais", "prêt"]);
  });
});

describe("searchModels", () => {
  const provider = { name: "groq", models: [model("llama-guard"), model("Whisper-large")] } as AiProvider;

  it("ne filtre rien sans recherche", () => expect(searchModels(provider, "  ")).toHaveLength(2));
  it("cherche dans le nom sans tenir compte des majuscules", () =>
    expect(searchModels(provider, "WHISPER").map((m) => m.name)).toEqual(["Whisper-large"]));
  it("garde tous les modèles quand la recherche vise le fournisseur", () => expect(searchModels(provider, "gro")).toHaveLength(2));
  it("rend une liste vide quand rien ne correspond", () => expect(searchModels(provider, "zzz")).toEqual([]));
});
