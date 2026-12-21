/** Carte des opérations avec filtres « toutes, entrées, sorties » (FR-009). */
import Box from "@mui/material/Box";
import Chip from "@mui/material/Chip";
import Typography from "@mui/material/Typography";
import { useState } from "react";
import { TEXTS } from "../constants/texts";
import { filterEntries } from "../services/entryFlow";
import type { Entry } from "../types/api";
import type { EntryFilter } from "../types/ui";
import { EntryList } from "./EntryList";

const FILTERS: { key: EntryFilter; label: string }[] = [
  { key: "all", label: TEXTS.flowAll },
  { key: "in", label: TEXTS.flowIn },
  { key: "out", label: TEXTS.flowOut },
];

export function EntryFeed({ entries }: { entries: Entry[] }) {
  const [filter, setFilter] = useState<EntryFilter>("all");

  return (
    <Box data-reveal sx={{ p: 2.5, borderRadius: "24px", bgcolor: "background.paper", display: "flex", flexDirection: "column", gap: 2 }}>
      <Typography component="h3" variant="h6">{TEXTS.entries}</Typography>
      <Box role="group" aria-label={TEXTS.flowFilters} sx={{ display: "flex", gap: 1 }}>
        {FILTERS.map(({ key, label }) => {
          const isOn = filter === key;
          return (
            <Chip key={key} component="button" type="button" label={label} aria-pressed={isOn} onClick={() => setFilter(key)}
              variant={isOn ? "filled" : "outlined"}
              sx={{ height: 40, px: 0.5, borderRadius: 99, fontWeight: 500, cursor: "pointer",
                ...(isOn && { bgcolor: "text.primary", color: "background.default", "&:hover": { bgcolor: "text.primary" } }) }} />
          );
        })}
      </Box>
      <EntryList entries={filterEntries(entries, filter)} />
    </Box>
  );
}
