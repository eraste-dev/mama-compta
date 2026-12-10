import react from "@vitejs/plugin-react-swc";
import { defineConfig } from "vite";

// Boucle locale uniquement : l'API n'a pas d'authentification.
export default defineConfig({
  plugins: [react()],
  server: { host: "127.0.0.1", port: 5173, proxy: { "/api": "http://127.0.0.1:8080" } },
});
