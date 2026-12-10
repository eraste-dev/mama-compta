/** Ce qui va être noté, en grand, avant la confirmation (FR-006, FR-007). */
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";
import { useRef } from "react";
import { KIND_NAMES } from "../constants/texts";
import { useReveal } from "../hooks/useReveal";
import { formatFrancs } from "../services/format";
import type { Reply } from "../types/api";
import { KindIcon } from "./KindIcon";

export function ProposalCard({ proposal }: { proposal: NonNullable<Reply["proposal"]> }) {
  const card = useRef<HTMLDivElement>(null);
  useReveal(card, { delay: 0.4 });

  return (
    <Box ref={card}><Box data-reveal sx={{ display: "flex", alignItems: "center", gap: 2, p: 2, borderRadius: "24px", bgcolor: "background.paper" }}>
      <KindIcon kind={proposal.kind} />
      <Box>
        <Typography color="text.secondary">{KIND_NAMES[proposal.kind]}</Typography>
        <Typography variant="h3">{formatFrancs(proposal.amount)}</Typography>
      </Box>
    </Box></Box>
  );
}
