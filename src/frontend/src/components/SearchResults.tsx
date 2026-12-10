/** Résultats de la recherche : une ligne par opération. */
import Box from "@mui/material/Box";
import ListItemButton from "@mui/material/ListItemButton";
import Typography from "@mui/material/Typography";
import { KIND_NAMES, TEXTS } from "../constants/texts";
import { useRecentEntries } from "../hooks/useRecentEntries";
import { formatFrancs } from "../services/format";
import { KindIcon } from "./KindIcon";

export function SearchResults({ query, onOpen }: { query: string; onOpen: () => void }) {
  const { entries, isError } = useRecentEntries(query, 30);
  const empty = isError ? TEXTS.loadError : query ? TEXTS.noMatch : TEXTS.noRecent;

  return (
    <Box sx={{ display: "flex", flexDirection: "column", px: 1.5, pb: 2 }}>
      <Typography variant="body2" color="text.secondary" sx={{ px: 1.5, py: 1 }}>
        {TEXTS.recentEntries}
      </Typography>
      {!entries.length && <Typography sx={{ px: 1.5 }}>{empty}</Typography>}
      {entries.map((entry) => (
        <ListItemButton key={entry.id} onClick={onOpen} sx={{ flexGrow: 0, gap: 1.5, px: 1.5, borderRadius: "12px" }}>
          <KindIcon kind={entry.kind} />
          <Box sx={{ flex: 1, minWidth: 0 }}>
            <Typography>{KIND_NAMES[entry.kind]}</Typography>
            <Typography noWrap variant="body2" color="text.secondary">{entry.label}</Typography>
          </Box>
          <Typography sx={{ fontWeight: 700, whiteSpace: "nowrap" }}>{formatFrancs(entry.amount)}</Typography>
        </ListItemButton>
      ))}
    </Box>
  );
}
