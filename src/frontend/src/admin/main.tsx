/** Point d'entrée du back-office : un bundle à part, jamais chargé par l'application des commerçantes. */
import "./admin.css";

import CssBaseline from "@mui/material/CssBaseline";
import { ThemeProvider } from "@mui/material/styles";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { AdminApp } from "./AdminApp";
import { adminTheme } from "./theme/adminTheme";

const root = document.getElementById("root");
if (!root) throw new Error("Élément #root absent");

createRoot(root).render(
  <StrictMode>
    <ThemeProvider theme={adminTheme}>
      <CssBaseline />
      <QueryClientProvider client={new QueryClient()}>
        <AdminApp />
      </QueryClientProvider>
    </ThemeProvider>
  </StrictMode>,
);
