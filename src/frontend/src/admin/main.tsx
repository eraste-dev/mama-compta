/** Point d'entrée du back-office : un bundle à part, jamais chargé par l'application des commerçantes. */
import "./admin.css";

import CssBaseline from "@mui/material/CssBaseline";
import { ThemeProvider } from "@mui/material/styles";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { ConfirmProvider } from "material-ui-confirm";
import { SnackbarProvider } from "notistack";
import { HashRouter } from "react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { AdminApp } from "./AdminApp";
import { adminTheme } from "./theme/adminTheme";

const root = document.getElementById("root");
if (!root) throw new Error("Élément #root absent");

createRoot(root).render(
  <StrictMode>
    <ThemeProvider theme={adminTheme} defaultMode="light" disableTransitionOnChange>
      <CssBaseline />
      <QueryClientProvider client={new QueryClient()}>
        <SnackbarProvider maxSnack={3} autoHideDuration={5000} anchorOrigin={{ vertical: "bottom", horizontal: "right" }}>
          <ConfirmProvider>
            {/* Adresse en « # » : l'API ne sert que /gestion-mc, aucune sous-adresse à prévoir côté serveur. */}
            <HashRouter><AdminApp /></HashRouter>
          </ConfirmProvider>
        </SnackbarProvider>
      </QueryClientProvider>
    </ThemeProvider>
  </StrictMode>,
);
