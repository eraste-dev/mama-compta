/** Configuration des parcours de bout en bout : l'application et l'API réelles, un seul navigateur à la fois. */
import { existsSync } from "node:fs";
import { homedir } from "node:os";
import { join } from "node:path";
import { defineConfig } from "@playwright/test";

/** Navigateur déjà présent sur le poste (révision 1248) ; `E2E_CHROMIUM` pour en indiquer un autre. */
const installed = join(homedir(), "AppData", "Local", "ms-playwright", "chromium-1248", "chrome-win64", "chrome.exe");
const executablePath = process.env.E2E_CHROMIUM ?? (existsSync(installed) ? installed : undefined);

// Graine fixée une fois pour tous les processus : même passage, mêmes phrases.
process.env.E2E_SEED ??= String(Date.now() % 1_000_000);

export default defineConfig({
  testDir: "./tests",
  // Une réponse du modèle local peut prendre une dizaine de secondes : parcours longs, jamais en parallèle.
  timeout: 240_000,
  workers: 1,
  fullyParallel: false,
  retries: 0,
  reporter: [["list"], ["json", { outputFile: "reports/playwright.json" }]],
  use: {
    baseURL: process.env.E2E_URL ?? "http://127.0.0.1:5173",
    viewport: { width: 420, height: 900 },
    locale: "fr-FR",
    // Sans animation, les boutons de réponse sont là tout de suite : parcours plus rapides.
    reducedMotion: "reduce",
    launchOptions: { executablePath },
  },
});
