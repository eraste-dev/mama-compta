/** Opérations confirmées, la plus récente en premier (FR-009), avec crédit, jour et estimation (FR-033, FR-034). */
import Box from "@mui/material/Box";
import Chip from "@mui/material/Chip";
import Typography from "@mui/material/Typography";
import { KIND_NAMES, TEXTS } from "../constants/texts";
import { directionOf } from "../services/entryFlow";
import { formatDay, formatFrancs, formatSigned } from "../services/format";
import type { Entry } from "../types/api";
import { KindIcon } from "./KindIcon";

/** Ce qui change le sens d'une opération est écrit en toutes lettres : jamais la couleur seule. */
function tagsOf(entry: Entry): string[] {
  const tags: string[] = [];
  if (entry.counterparty) tags.push(entry.counterparty);
  if (entry.occurredOn && entry.occurredOn !== entry.recordedAt.slice(0, 10)) tags.push(formatDay(entry.occurredOn));
  if (entry.estimated) tags.push(TEXTS.estimate);
  if (entry.pending && entry.left > 0) {
    const template = entry.kind === "purchase" ? TEXTS.toPay : TEXTS.toCollect;
    tags.push(template.replace("{amount}", formatFrancs(entry.left)));
  }
  return tags;
}

/** Le signe est écrit : « + » pour une entrée, « − » pour une sortie, rien pour l'épargne. */
const SIGNS = { in: "+", out: "−", aside: "" } as const;

export function EntryList({ entries }: { entries: Entry[] }) {
  if (entries.length === 0) return <Typography data-reveal color="text.secondary">{TEXTS.noEntry}</Typography>;

  return (
    <Box component="ul" sx={{ display: "flex", flexDirection: "column", gap: 2, p: 0, m: 0, listStyle: "none" }}>
      {[...entries].reverse().map((entry) => (
        <Box data-reveal component="li" key={entry.id} sx={{ display: "flex", alignItems: "center", gap: 1.5 }}>
          <KindIcon kind={entry.kind} />
          <Box sx={{ flex: 1, minWidth: 0 }}>
            <Typography>{KIND_NAMES[entry.kind]}</Typography>
            <Typography variant="body2" color="text.secondary" noWrap>
              {entry.label}
            </Typography>
            <Box sx={{ display: "flex", flexWrap: "wrap", gap: 0.5, mt: 0.5 }}>
              {tagsOf(entry).map((tag) => (
                <Chip key={tag} label={tag} size="small" variant="outlined" />
              ))}
            </Box>
          </Box>
          <Typography sx={{ fontWeight: 700, whiteSpace: "nowrap", fontVariantNumeric: "tabular-nums" }}>
            {formatSigned(entry.amount, SIGNS[directionOf(entry.kind)])}
          </Typography>
        </Box>
      ))}
    </Box>
  );
}
