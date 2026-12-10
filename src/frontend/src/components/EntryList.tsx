/** Opérations confirmées, la plus récente en premier (FR-009). */
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { KIND_NAMES, TEXTS } from "../constants/texts";
import { formatFrancs } from "../services/format";
import type { Entry } from "../types/api";
import { KindIcon } from "./KindIcon";

export function EntryList({ entries }: { entries: Entry[] }) {
  if (entries.length === 0) return <Typography data-reveal color="text.secondary">{TEXTS.noEntry}</Typography>;

  return (
    <Box component="ul" sx={{ display: "flex", flexDirection: "column", gap: 2 }}>
      {[...entries].reverse().map((entry) => (
        <Box data-reveal component="li" key={entry.id} sx={{ display: "flex", alignItems: "center", gap: 1.5 }}>
          <KindIcon kind={entry.kind} />
          <Box sx={{ flex: 1, minWidth: 0 }}>
            <Typography>{KIND_NAMES[entry.kind]}</Typography>
            <Typography variant="body2" color="text.secondary" noWrap>
              {entry.label}
            </Typography>
          </Box>
          <Typography sx={{ fontWeight: 700, whiteSpace: "nowrap" }}>{formatFrancs(entry.amount)}</Typography>
        </Box>
      ))}
    </Box>
  );
}
