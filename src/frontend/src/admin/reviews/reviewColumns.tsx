/** Colonnes de la file de revue : le texte entendu, le motif, de quoi corriger ou rejeter (FR-016, FR-021). */
import Button from "@mui/material/Button";
import Chip from "@mui/material/Chip";
import TextField from "@mui/material/TextField";
import type { GridColDef } from "@mui/x-data-grid";
import { useState } from "react";
import { ADMIN } from "../../constants/texts";
import { formatDateTime } from "../../services/format";
import type { Review } from "../../types/admin";

interface Handlers {
  disabled: boolean;
  onResolve: (id: string, text: string) => void;
  onReject: (review: Review) => void;
}

/** Champ de correction et boutons d'une ligne ; le brouillon vit dans la cellule. */
function CorrectionCell({ review, disabled, onResolve, onReject }: Handlers & { review: Review }) {
  const [draft, setDraft] = useState("");
  const corrected = draft.trim();
  return (
    <>
      <TextField size="small" fullWidth value={draft} onChange={(event) => setDraft(event.target.value)}
        onKeyDown={(event) => event.stopPropagation()} // la grille ne doit pas capter la frappe (espace, flèches)
        slotProps={{ htmlInput: { "aria-label": `${ADMIN.correctedFor} : ${review.text}`, maxLength: 500 } }} />
      <Button size="small" variant="contained" disabled={disabled || !corrected} sx={{ mx: 1 }}
        aria-label={`${ADMIN.correct} : ${review.text}`} onClick={() => onResolve(review.id, corrected)}>
        {ADMIN.correct}
      </Button>
      <Button size="small" color="inherit" disabled={disabled}
        aria-label={`${ADMIN.reject} : ${review.text}`} onClick={() => onReject(review)}>{ADMIN.reject}</Button>
    </>
  );
}

/** @param handlers actions partagées par toutes les lignes. */
export function reviewColumns(handlers: Handlers): GridColDef<Review>[] {
  return [
    { field: "queuedAt", headerName: ADMIN.colWhen, width: 180, type: "dateTime", valueGetter: (_, row) => new Date(row.queuedAt),
      valueFormatter: (value: Date) => formatDateTime(value.toISOString()) },
    { field: "reason", headerName: ADMIN.colReason, width: 190, valueGetter: (_, row) => ADMIN.reasons[row.reason],
      renderCell: ({ value }) => <Chip size="small" variant="outlined" label={value} /> },
    { field: "text", headerName: ADMIN.colHeard, flex: 1, minWidth: 220 },
    { field: "correction", headerName: ADMIN.correctedFor, flex: 1.4, minWidth: 460, sortable: false, filterable: false,
      disableExport: true, renderCell: ({ row }) => <CorrectionCell review={row} {...handlers} /> },
  ];
}
