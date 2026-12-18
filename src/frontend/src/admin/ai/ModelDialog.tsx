/** Formulaire d'un modèle : nom, genre (dialogue, vecteurs, voix) et effort de raisonnement (FR-042). */
import Button from "@mui/material/Button";
import Dialog from "@mui/material/Dialog";
import DialogActions from "@mui/material/DialogActions";
import DialogContent from "@mui/material/DialogContent";
import DialogTitle from "@mui/material/DialogTitle";
import MenuItem from "@mui/material/MenuItem";
import Stack from "@mui/material/Stack";
import TextField from "@mui/material/TextField";
import { useState } from "react";
import { ADMIN } from "../../constants/texts";
import type { AiModel, ModelInput, ModelKind } from "../../types/admin";

interface Props {
  initial?: AiModel;
  isBusy: boolean;
  onSave: (input: ModelInput) => void;
  onClose: () => void;
}

const KINDS: ModelKind[] = ["text", "embedding", "speech"];
const EFFORTS = ["none", "low", "medium", "high"];

export function ModelDialog({ initial, isBusy, onSave, onClose }: Props) {
  const [form, setForm] = useState<ModelInput>({
    name: initial?.name ?? "",
    kind: initial?.kind ?? "text",
    reasoningEffort: initial?.reasoningEffort ?? "",
  });
  const set = (patch: Partial<ModelInput>) => setForm((previous) => ({ ...previous, ...patch }));
  const canSave = form.name.trim() !== "" && !isBusy;

  return (
    <Dialog open onClose={onClose} fullWidth maxWidth="sm">
      <DialogTitle>{initial ? ADMIN.ai.editModel : ADMIN.ai.addModel}</DialogTitle>
      <DialogContent>
        <Stack spacing={2.5} sx={{ pt: 1 }}>
          <TextField label={ADMIN.ai.modelName} value={form.name} onChange={(e) => set({ name: e.target.value })} autoFocus />
          <TextField select label={ADMIN.ai.modelKind} value={form.kind} onChange={(e) => set({ kind: e.target.value as ModelKind })}>
            {KINDS.map((kind) => <MenuItem key={kind} value={kind}>{ADMIN.ai.kind[kind]}</MenuItem>)}
          </TextField>
          <TextField select label={ADMIN.ai.effort} value={form.reasoningEffort} onChange={(e) => set({ reasoningEffort: e.target.value })}>
            <MenuItem value="">{ADMIN.ai.effortDefault}</MenuItem>
            {EFFORTS.map((effort) => <MenuItem key={effort} value={effort}>{effort}</MenuItem>)}
          </TextField>
        </Stack>
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2 }}>
        <Button onClick={onClose}>{ADMIN.ai.cancel}</Button>
        <Button variant="contained" disabled={!canSave} onClick={() => onSave({ ...form, name: form.name.trim() })}>
          {ADMIN.ai.save}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
