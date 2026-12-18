/**
 * Thème du back-office : clair par défaut, sombre au choix. Surfaces neutres (graphite),
 * texte en trois rôles, et un seul accent : le terracotta du logo, réservé à la sélection,
 * aux actions principales et à la mise au point. Séparé de l'application des commerçantes.
 */
import { createTheme } from "@mui/material/styles";

const FONT = "'DM Sans Variable', 'Segoe UI', system-ui, sans-serif";
const BRAND = "#C4432B"; // couleur réelle du logo

export const adminTheme = createTheme({
  cssVariables: { colorSchemeSelector: "data" },
  colorSchemes: {
    light: {
      palette: {
        primary: { main: BRAND, contrastText: "#FFFFFF" },
        success: { main: "#2E7D4F" },
        warning: { main: "#9A6700" },
        error: { main: "#B3261E" },
        background: { default: "#F5F6F7", paper: "#FFFFFF" },
        text: { primary: "#15181C", secondary: "#5B6470", disabled: "#9AA2AD" },
        divider: "rgba(21, 24, 28, 0.08)",
      },
    },
    dark: {
      palette: {
        primary: { main: "#E5694F", contrastText: "#1B0D09" },
        success: { main: "#4CB782" },
        warning: { main: "#D9A441" },
        error: { main: "#F2706A" },
        background: { default: "#0F1114", paper: "#16191D" },
        text: { primary: "#ECEEF1", secondary: "#9AA3AF", disabled: "#5F6773" },
        divider: "rgba(255, 255, 255, 0.08)",
      },
    },
  },
  typography: {
    fontFamily: FONT,
    fontSize: 14,
    h1: { fontSize: "1.5rem", fontWeight: 500, letterSpacing: "-0.01em", lineHeight: 1.3 },
    h2: { fontSize: "1rem", fontWeight: 500 },
    button: { textTransform: "none", fontWeight: 500 },
  },
  components: {
    MuiButton: { defaultProps: { disableElevation: true } },
    MuiPaper: { styleOverrides: { root: { backgroundImage: "none" } } },
    MuiChip: { styleOverrides: { root: { fontWeight: 500 } } },
    MuiTooltip: { styleOverrides: { tooltip: { fontSize: 12 } } },
  },
});
