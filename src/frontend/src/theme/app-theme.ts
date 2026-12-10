/**
 * Couleurs de Maman Compta posées sur le thème Minimal (clair et sombre),
 * sans modifier les fichiers du thème repris.
 */
import { createPaletteChannel } from "minimal-shared/utils";
import { customShadows } from "./core/custom-shadows";
import { palette } from "./core/palette";
import { shadows } from "./core/shadows";
import { createTheme } from "./create-theme";

const tones = (main: string, light: string, dark: string, contrastText: string) =>
  createPaletteChannel({ lighter: light, light, main, dark, darker: dark, contrastText });

const ground = (def: string, paper: string, neutral: string) =>
  createPaletteChannel({ default: def, paper, neutral });

const light = {
  ...palette.light,
  primary: tones("#C4432B", "#F4846A", "#9E321E", "#FFFFFF"),
  success: tones("#12734A", "#4CC38A", "#0B5234", "#FFFFFF"),
  background: ground("#FAFAF9", "#FFFFFF", "#F0EFED"),
};

const dark = {
  ...palette.light,
  mode: "dark" as const,
  primary: tones("#FF8A6E", "#FFB09C", "#F26A4B", "#1B0A06"),
  success: tones("#4CC38A", "#8BE0B5", "#2E9E6B", "#04170E"),
  text: createPaletteChannel({ primary: "#F6F1EF", secondary: "#B4AAA6", disabled: "#7A716E" }),
  background: ground("#121010", "#1D1A19", "#282322"),
  divider: "rgba(255,255,255,0.12)",
};

export const appTheme = createTheme({
  themeOverrides: {
    shape: { borderRadius: 16 },
    colorSchemes: {
      light: { palette: light },
      dark: { palette: dark, shadows: shadows.light, customShadows: customShadows.light },
    },
  },
});
