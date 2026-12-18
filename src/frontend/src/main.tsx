/** Point d'assemblage : thème clair/sombre, cache des données et application. */
import "./global.css";

import CssBaseline from "@mui/material/CssBaseline";
import { ThemeProvider } from "@mui/material/styles";
import { QueryClientProvider } from "@tanstack/react-query";
import { HashRouter } from "react-router";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { MerchantProvider } from "./components/MerchantProvider";
import { ensureMerchantId } from "./services/identity";
import { createQueryClient } from "./services/queryClient";
import { prepareVoices } from "./services/speech";
import { appTheme } from "./theme/app-theme";

prepareVoices();

const root = document.getElementById("root");
if (!root) throw new Error("Élément #root absent");

// L'identifiant est obtenu avant le premier affichage : toute l'interface l'attend.
void ensureMerchantId().then((merchantId) =>
  createRoot(root).render(
    <StrictMode>
      <ThemeProvider theme={appTheme} defaultMode="system" disableTransitionOnChange>
        <CssBaseline />
        <QueryClientProvider client={createQueryClient()}>
          <MerchantProvider merchantId={merchantId}>
            {/* Adresse en « # » : l'API ne sert que « / », aucune sous-adresse à prévoir côté serveur. */}
            <HashRouter><App /></HashRouter>
          </MerchantProvider>
        </QueryClientProvider>
      </ThemeProvider>
    </StrictMode>,
  ),
);
