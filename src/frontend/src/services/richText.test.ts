import { describe, expect, it } from "vitest";
import { parseRich, plainText } from "./richText";

describe("richText", () => {
  it("découpe le gras écrit à la façon de WhatsApp", () => {
    expect(parseRich("Je note *vos ventes* ici")).toEqual([
      { text: "Je note ", bold: false },
      { text: "vos ventes", bold: true },
      { text: " ici", bold: false },
    ]);
  });

  it("laisse intact un texte sans marque", () => {
    expect(parseRich("Bonjour")).toEqual([{ text: "Bonjour", bold: false }]);
  });

  it("ne met pas en gras une étoile isolée ou non fermée", () => {
    expect(parseRich("5 * 3 et *oups")).toEqual([{ text: "5 * 3 et *oups", bold: false }]);
  });

  it("enlève les marques pour la voix, sans toucher aux mots", () => {
    expect(plainText("Je note *vos ventes*.\n• Effacez *tout*")).toBe("Je note vos ventes.\n• Effacez tout");
  });
});
