/** Une ligne de la file de revue : le texte entendu, le motif, et de quoi corriger ou rejeter (FR-016, FR-021). */
import Button from "@mui/material/Button";
import Chip from "@mui/material/Chip";
import TableCell from "@mui/material/TableCell";
import TableRow from "@mui/material/TableRow";
import TextField from "@mui/material/TextField";
import { useState } from "react";
import { ADMIN } from "../../constants/texts";
import type { Review } from "../../types/admin";

interface Props {
  review: Review;
  disabled: boolean;
  onResolve: (text: string) => void;
  onReject: () => void;
}

export function ReviewRowView({ review, disabled, onResolve, onReject }: Props) {
  const [draft, setDraft] = useState("");
  const corrected = draft.trim();

  return (
    <TableRow hover>
      <TableCell sx={{ whiteSpace: "nowrap" }}>{new Date(review.queuedAt).toLocaleString("fr-FR")}</TableCell>
      <TableCell><Chip size="small" variant="outlined" label={ADMIN.reasons[review.reason]} /></TableCell>
      <TableCell>{review.text}</TableCell>
      <TableCell sx={{ minWidth: 280 }}>
        <TextField size="small" fullWidth value={draft} onChange={(event) => setDraft(event.target.value)}
          slotProps={{ htmlInput: { "aria-label": `${ADMIN.correctedFor} : ${review.text}`, maxLength: 500 } }} />
      </TableCell>
      <TableCell sx={{ whiteSpace: "nowrap" }}>
        <Button size="small" variant="contained" disabled={disabled || !corrected} sx={{ mr: 1 }}
          aria-label={`${ADMIN.correct} : ${review.text}`} onClick={() => onResolve(corrected)}>{ADMIN.correct}</Button>
        <Button size="small" color="inherit" disabled={disabled}
          aria-label={`${ADMIN.reject} : ${review.text}`} onClick={onReject}>{ADMIN.reject}</Button>
      </TableCell>
    </TableRow>
  );
}
