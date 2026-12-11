/** Accord explicite avant d'activer un fournisseur hors de la machine (NFR-007, FR-030). */
import Button from "@mui/material/Button";
import Checkbox from "@mui/material/Checkbox";
import Dialog from "@mui/material/Dialog";
import DialogActions from "@mui/material/DialogActions";
import DialogContent from "@mui/material/DialogContent";
import DialogContentText from "@mui/material/DialogContentText";
import DialogTitle from "@mui/material/DialogTitle";
import FormControlLabel from "@mui/material/FormControlLabel";
import { useState } from "react";
import { ADMIN } from "../../constants/texts";

interface Props {
  isOpen: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}

export function ConfirmExternalDialog({ isOpen, onConfirm, onCancel }: Props) {
  const [isChecked, setChecked] = useState(false);
  const close = () => {
    setChecked(false);
    onCancel();
  };

  return (
    <Dialog open={isOpen} onClose={close} aria-labelledby="external-title">
      <DialogTitle id="external-title">{ADMIN.confirmTitle}</DialogTitle>
      <DialogContent>
        <DialogContentText>{ADMIN.confirmBody}</DialogContentText>
        <FormControlLabel sx={{ mt: 2 }} label={ADMIN.confirmCheck}
          control={<Checkbox checked={isChecked} onChange={(event) => setChecked(event.target.checked)} />} />
      </DialogContent>
      <DialogActions>
        <Button color="inherit" onClick={close}>{ADMIN.cancel}</Button>
        <Button variant="contained" disabled={!isChecked} onClick={() => { setChecked(false); onConfirm(); }}>
          {ADMIN.confirm}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
