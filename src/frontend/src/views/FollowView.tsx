/** Résultats et opérations notées (FR-009, FR-011). */
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import CircularProgress from "@mui/material/CircularProgress";
import Typography from "@mui/material/Typography";
import { useRef } from "react";
import { AccentTitle } from "../components/AccentTitle";
import { ScrollArea } from "../components/ScrollArea";
import { EntryFeed } from "../components/EntryFeed";
import { FlowRing } from "../components/FlowRing";
import { FlowTiles } from "../components/FlowTiles";
import { ProductBars } from "../components/ProductBars";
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
    <Box ref={view} sx={{ display: "flex", flexDirection: "column", gap: 2.5, pb: 2, width: 1, maxWidth: 600, mx: "auto" }}>
      <AccentTitle lead={TEXTS.followLead} accent={TEXTS.followAccent} align="left" />
      {isError && <Alert severity="error">{TEXTS.loadError}</Alert>}
      {!data && !isError && <CircularProgress />}
      {data && (
        // Un seul écran à la fois, même sur ordinateur : une colonne étroite, comme sur un téléphone.
        <>
          <Results journal={data} />
          <FlowTiles />
          <FlowRing />
          <ProductBars />
          <EntryFeed entries={data.entries} />
          <ReportCard />
        </>
      )}
      <Typography variant="body2" color="text.secondary">
        {TEXTS.demoData}
      </Typography>
    </Box>
    </ScrollArea>
  );
}
