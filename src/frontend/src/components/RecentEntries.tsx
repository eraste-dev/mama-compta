/** « Récents » du tiroir : les opérations réellement notées. */
import Typography from "@mui/material/Typography";
import { KIND_NAMES, TEXTS } from "../constants/texts";
import { useRecentEntries } from "../hooks/useRecentEntries";
import { formatFrancs } from "../services/format";
import { DrawerRow } from "./DrawerRow";

export function RecentEntries({ onOpen }: { onOpen: () => void }) {
  const { entries, isError } = useRecentEntries();

  return (
    <>
      <Typography variant="body2" color="text.secondary" sx={{ px: 1.5, pt: 4, pb: 1 }}>
        {TEXTS.recent}
      </Typography>
      {!entries.length && (
        <Typography variant="body2" color="text.secondary" sx={{ px: 1.5, py: 1 }}>{isError ? TEXTS.loadError : TEXTS.noRecent}</Typography>
      )}
      {entries.map((entry) => (
        <DrawerRow key={entry.id} onClick={onOpen}>
          <Typography noWrap variant="body2">
            {KIND_NAMES[entry.kind]} · {formatFrancs(entry.amount)}
          </Typography>
        </DrawerRow>
      ))}
    </>
  );
}
