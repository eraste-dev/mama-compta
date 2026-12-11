import { resolve } from "node:path";
import react from "@vitejs/plugin-react-swc";
import { defineConfig } from "vite";

// Boucle locale uniquement. Deux pages, deux bundles : l'application des commerçantes
// (index.html) et le back-office (admin.html, servi sur /gestion-mc par l'API).
export default defineConfig({
  plugins: [react()],
  server: {
    host: "127.0.0.1",
    port: 5173,
    proxy: {
      "/api": {
        target: "http://127.0.0.1:8080",
        // Le back-office refuse une écriture dont l'origine n'est pas l'hôte appelé (CSRF) :
        // le proxy doit donc garder l'hôte d'origine au lieu de celui de l'API.
        configure: (proxy) => {
          proxy.on("proxyReq", (proxyReq, req) => {
            if (req.headers.host) proxyReq.setHeader("Host", req.headers.host);
          });
        },
      },
    },
  },
  build: {
    rollupOptions: { input: { main: resolve(__dirname, "index.html"), admin: resolve(__dirname, "admin.html") } },
  },
});
