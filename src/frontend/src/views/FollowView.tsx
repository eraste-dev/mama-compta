/** Résultats et opérations notées (FR-009, FR-011). */
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import CircularProgress from "@mui/material/CircularProgress";
import Typography from "@mui/material/Typography";
import { useRef } from "react";
import { AccentTitle } from "../components/AccentTitle";
import { ScrollArea } from "../components/ScrollArea";
import { EntryList } from "../components/EntryList";
import { ReportCard } from "../components/ReportCard";
import { Results } from "../components/Results";
import { TEXTS } from "../constants/texts";
import { useMerchantId } from "../hooks/useMerchantId";
import { useJournal } from "../hooks/useJournal";
import { useReveal } from "../hooks/useReveal";

export function FollowView({ active }: { active: boolean }) {
  const view = useRef<HTMLDivElement>(null);
  useReveal(view, { active });
  const { data, isError } = useJournal(useMerchantId());

  return (
    <ScrollArea>
    <Box ref={view} sx={{ display: "flex", flexDirection: "column", gap: 3, pb: 2 }}>
      <AccentTitle lead={TEXTS.followLead} accent={TEXTS.followAccent} />
      {isError && <Alert severity="error">{TEXTS.loadError}</Alert>}
      {!data && !isError && <CircularProgress />}
      {data && (
        // Sur ordinateur : résultats à gauche, opérations à droite.
        <Box sx={{ display: "grid", gridTemplateColumns: { xs: "1fr", md: "1fr 1fr" }, gap: { xs: 3, md: 5 },
          alignItems: "start" }}>
          <Box sx={{ display: "flex", flexDirection: "column", gap: 3 }}>
            <Results journal={data} />
            <ReportCard />
          </Box>
          <Box sx={{ display: "flex", flexDirection: "column", gap: 2 }}>
            <Typography data-reveal component="h3" variant="h6">
              {TEXTS.entries}
            </Typography>
            <EntryList entries={data.entries} />
          </Box>
        </Box>
      )}
      <Typography variant="body2" color="text.secondary">
        {TEXTS.demoData}
      </Typography>
    </Box>
    </ScrollArea>
  );
}
