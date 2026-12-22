/** Fenêtres de la liste des conversations : renommer, et confirmer la suppression (FR-039). */
import Button from "@mui/material/Button";
import Dialog from "@mui/material/Dialog";
import DialogActions from "@mui/material/DialogActions";
import DialogContent from "@mui/material/DialogContent";
import DialogContentText from "@mui/material/DialogContentText";
import DialogTitle from "@mui/material/DialogTitle";
import TextField from "@mui/material/TextField";
import { useState } from "react";
import { CHATS } from "../constants/texts";

const MAX_TITLE = 60; // identique au serveur (chat.MaxTitle)

interface RenameProps {
  initial: string;
  hasFailed: boolean;
  onSave: (title: string) => void;
  onClose: () => void;
}

export function RenameDialog({ initial, hasFailed, onSave, onClose }: RenameProps) {
  const [title, setTitle] = useState(initial);
  const clean = title.trim();
  const canSave = clean.length > 0 && clean.length <= MAX_TITLE;

  return (
    <Dialog open onClose={onClose} fullWidth maxWidth="xs">
      <DialogTitle>{CHATS.renameTitle}</DialogTitle>
      <DialogContent>
        <TextField autoFocus fullWidth margin="dense" label={CHATS.renameLabel} value={title}
          error={hasFailed} helperText={hasFailed ? CHATS.failed : " "} slotProps={{ htmlInput: { maxLength: MAX_TITLE } }}
          onChange={(event) => setTitle(event.target.value)}
          onKeyDown={(event) => { if (event.key === "Enter" && canSave) onSave(clean); }} />
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2 }}>
        <Button onClick={onClose}>{CHATS.cancel}</Button>
        <Button variant="contained" disabled={!canSave} onClick={() => onSave(clean)}>{CHATS.save}</Button>
      </DialogActions>
    </Dialog>
  );
}

interface DeleteProps {
  title: string;
  hasFailed: boolean;
  onConfirm: () => void;
  onClose: () => void;
}

export function DeleteDialog({ title, hasFailed, onConfirm, onClose }: DeleteProps) {
  return (
    <Dialog open onClose={onClose} fullWidth maxWidth="xs">
      <DialogTitle>{CHATS.deleteTitle}</DialogTitle>
      <DialogContent>
        <DialogContentText sx={{ mb: 1, overflowWrap: "anywhere" }}>« {title} »</DialogContentText>
        <DialogContentText color={hasFailed ? "error" : undefined}>
          {hasFailed ? CHATS.failed : CHATS.deleteBody}
        </DialogContentText>
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2 }}>
        <Button onClick={onClose}>{CHATS.cancel}</Button>
        <Button variant="contained" color="error" onClick={onConfirm}>{CHATS.delete}</Button>
      </DialogActions>
    </Dialog>
  );
}
