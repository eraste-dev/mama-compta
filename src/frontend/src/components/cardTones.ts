/** Teintes pastel des cartes d'accueil, en clair et en sombre : fond dégradé et encre du texte. */
interface Tone {
  from: string;
  to: string;
  ink: string;
}

export const CARD_TONES: Record<"sale" | "purchase" | "expense" | "gain", { light: Tone; dark: Tone }> = {
  sale: {
    light: { from: "#d9f2e0", to: "#f0f9e4", ink: "#14502e" },
    dark: { from: "rgba(70,170,110,.30)", to: "rgba(70,170,110,.12)", ink: "#a6e3bd" },
  },
  purchase: {
    light: { from: "#d8e7fb", to: "#eef6ff", ink: "#123765" },
    dark: { from: "rgba(70,130,220,.32)", to: "rgba(70,130,220,.12)", ink: "#b3d1fb" },
  },
  expense: {
    light: { from: "#fde3c8", to: "#fff4e2", ink: "#6a3508" },
    dark: { from: "rgba(230,140,50,.30)", to: "rgba(230,140,50,.12)", ink: "#fcd09a" },
  },
  gain: {
    light: { from: "#fbdae5", to: "#f4e8fb", ink: "#6b1d3d" },
    dark: { from: "rgba(210,80,130,.30)", to: "rgba(210,80,130,.12)", ink: "#f5b5cc" },
  },
};
