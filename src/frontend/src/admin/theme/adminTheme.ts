/** Thème du back-office : sombre et dense, repris de l'esprit de Docker Desktop (barre bleue,
 * barre latérale sombre, tableaux à filets fins). Séparé de l'application des commerçantes. */
import { createTheme } from "@mui/material/styles";

export const dockerBlue = "#0B2D7A"; // barre du haut
export const surface = {
  page: "#0E1117",
  side: "#12161D",
  raised: "#171C25",
  line: "#252B36",
} as const;

export const adminTheme = createTheme({
  palette: {
    mode: "dark",
    primary: { main: "#4C8DFF" },
    success: { main: "#3FB950" },
    error: { main: "#F85149" },
    warning: { main: "#D29922" },
    background: { default: surface.page, paper: surface.raised },
    text: { primary: "#E6EAF2", secondary: "#98A2B3" },
    divider: surface.line,
  },
  shape: { borderRadius: 6 },
  typography: {
    fontFamily: "'DM Sans Variable', 'Segoe UI', system-ui, sans-serif",
    h1: { fontSize: "1.5rem", fontWeight: 600 },
    h2: { fontSize: "1rem", fontWeight: 600 },
    button: { textTransform: "none", fontWeight: 500 },
  },
  components: {
    MuiTableCell: { styleOverrides: { root: { borderColor: surface.line }, head: { color: "#98A2B3", fontWeight: 600 } } },
    MuiOutlinedInput: { styleOverrides: { root: { backgroundColor: surface.page } } },
  },
});
