/** Thèmes de la page de connexion, clair et sombre, choisis selon le réglage du système (FR-028).
 * Pourquoi : écran minimal, une seule teinte d'accent, les surfaces restent neutres. */
import { createTheme, type Theme } from "@mui/material/styles";

export type LoginMode = "light" | "dark";

const PALETTES = {
  dark: { page: "#0E1117", panel: "#12161D", line: "#252B36", ink: "#E6EAF2", muted: "#98A2B3", accent: "#4C8DFF", onAccent: "#0E1117" },
  light: { page: "#F6F7F9", panel: "#FFFFFF", line: "#E3E6EB", ink: "#0F172A", muted: "#475569", accent: "#0B2D7A", onAccent: "#FFFFFF" },
} as const;

export const makeLoginTheme = (mode: LoginMode): Theme => {
  const c = PALETTES[mode];
  return createTheme({
    palette: {
      mode,
      primary: { main: c.accent, contrastText: c.onAccent },
      background: { default: c.page, paper: c.panel },
      text: { primary: c.ink, secondary: c.muted },
      divider: c.line,
    },
    shape: { borderRadius: 10 },
    typography: {
      fontFamily: "'DM Sans Variable', 'Segoe UI', system-ui, sans-serif",
      h1: { fontSize: "1.5rem", fontWeight: 600, letterSpacing: "-0.01em" },
      button: { textTransform: "none", fontWeight: 500 },
    },
    components: {
      MuiButton: { styleOverrides: { root: { minHeight: 48, boxShadow: "none" } } },
    },
  });
};
