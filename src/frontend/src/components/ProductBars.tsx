/** Barres horizontales : les ventes de chaque produit du mois, la plus grande en premier (FR-041). */
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { keyframes } from "@mui/system";
import { TEXTS } from "../constants/texts";
import { useMerchantId } from "../hooks/useMerchantId";
import { useReport } from "../hooks/useReport";
import { barShares } from "../services/chartMath";
import { formatFrancs } from "../services/format";

/** Les barres poussent depuis la gauche en 500 ms : transformation seule, sans changer la largeur. */
const grow = keyframes`from { transform: scaleX(0); }`;
const MAX_ROWS = 5;

export function ProductBars() {
  const { data } = useReport(useMerchantId(), "month");
  const products = [...(data?.products ?? [])].sort((a, b) => b.sales - a.sales).slice(0, MAX_ROWS);
  if (products.length === 0) return null;
  const shares = barShares(products.map((p) => p.sales));

  return (
    <Box data-reveal sx={{ py: 1, display: "flex", flexDirection: "column", gap: 2 }}>
      <Typography component="h3" variant="h6">{TEXTS.productsTitle}</Typography>
      <Box component="ul" sx={{ display: "flex", flexDirection: "column", gap: 2, p: 0, m: 0, listStyle: "none" }}>
        {products.map((product, index) => (
          <Box component="li" key={product.label} sx={{ display: "flex", flexDirection: "column", gap: 0.75 }}>
            <Box sx={{ display: "flex", justifyContent: "space-between", gap: 2 }}>
              <Typography noWrap>{product.label}</Typography>
              <Typography sx={{ fontWeight: 600, fontVariantNumeric: "tabular-nums" }}>{formatFrancs(product.sales)}</Typography>
            </Box>
            <Box sx={{ height: 10, borderRadius: 99, bgcolor: "background.neutral", overflow: "hidden" }}>
              <Box sx={{ height: 1, borderRadius: 99, bgcolor: "success.main", transformOrigin: "left",
                width: `${Math.max(shares[index] * 100, 2)}%`, animation: `${grow} .5s ease-out`,
                "@media (prefers-reduced-motion: reduce)": { animation: "none" } }} />
            </Box>
            <Typography variant="body2" color="text.secondary">
              {product.marginKnown ? `${TEXTS.reportMargin} ${formatFrancs(product.margin)}` : TEXTS.reportMarginUnknown}
            </Typography>
          </Box>
        ))}
      </Box>
    </Box>
  );
}
