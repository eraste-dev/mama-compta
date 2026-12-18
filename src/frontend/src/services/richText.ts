/**
 * Mise en forme minimale des messages, à la façon de WhatsApp : *gras*.
 * Pourquoi : le même texte doit s'afficher dans le simulateur et, plus tard, sur WhatsApp
 * (FR-001), qui comprend déjà cette syntaxe. Aucun HTML n'est lu : React échappe tout.
 */

/** Un morceau de texte, en gras ou non. */
export interface RichSegment {
  text: string;
  bold: boolean;
}

// Une étoile collée au texte, du texte sans étoile ni saut de ligne, une étoile collée : « *vos ventes* ».
// Les étoiles entourées d'espaces (« 5 * 3 ») ne forment pas de gras.
const BOLD = /\*(?=\S)([^*\n]*\S)\*/g;

/** Découpe un texte en morceaux gras et normaux. Une étoile seule ou non fermée reste du texte. */
export function parseRich(text: string): RichSegment[] {
  const segments: RichSegment[] = [];
  let last = 0;
  for (const match of text.matchAll(BOLD)) {
    if (match.index > last) segments.push({ text: text.slice(last, match.index), bold: false });
    segments.push({ text: match[1], bold: true });
    last = match.index + match[0].length;
  }
  if (last < text.length) segments.push({ text: text.slice(last), bold: false });
  return segments;
}

/** Le texte sans marques, pour la voix : la synthèse ne doit pas dire « étoile ». */
export function plainText(text: string): string {
  return text.replace(BOLD, "$1");
}
