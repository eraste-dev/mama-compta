/** Marque : une onde de voix dont la silhouette dessine un « M ». Même dessin que public/brand/logo.svg. */
import Box from "@mui/material/Box";

export function Logo({ size = 40 }: { size?: number }) {
  // Balises SVG simples : Box prendrait `width` et `height` pour du style.
  return (
    <Box component="svg" viewBox="0 0 40 40" aria-hidden sx={{ width: size, height: size, flexShrink: 0 }}>
      <rect width="40" height="40" rx="13" style={{ fill: "var(--palette-primary-main)" }} />
      <path d="M10 28V13M15 17v5M20 20v6M25 17v5M30 28V13" strokeWidth="3" strokeLinecap="round"
        style={{ stroke: "var(--palette-primary-contrastText)" }} />
    </Box>
  );
}
