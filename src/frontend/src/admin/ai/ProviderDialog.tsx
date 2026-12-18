/** Formulaire d'un fournisseur d'IA : adaptateur, adresse, variable de la clé, sortie des données (FR-042). */
import Button from "@mui/material/Button";
import Dialog from "@mui/material/Dialog";
import DialogActions from "@mui/material/DialogActions";
import DialogContent from "@mui/material/DialogContent";
import DialogTitle from "@mui/material/DialogTitle";
import FormControlLabel from "@mui/material/FormControlLabel";
import MenuItem from "@mui/material/MenuItem";
import Stack from "@mui/material/Stack";
import Switch from "@mui/material/Switch";
import TextField from "@mui/material/TextField";
import { useState } from "react";
import { ADMIN } from "../../constants/texts";
import type { AiProvider, ProviderInput } from "../../types/admin";

interface Props {
  /** Fournisseur à modifier ; absent : création. */
  initial?: AiProvider;
  isBusy: boolean;
  onSave: (input: ProviderInput) => void;
  onClose: () => void;
}

const empty: ProviderInput = { name: "", type: "openai_compatible", baseUrl: "", apiKeyEnv: "", externalData: false };

export function ProviderDialog({ initial, isBusy, onSave, onClose }: Props) {
  const [form, setForm] = useState<ProviderInput>(
    initial
      ? { name: initial.name, type: initial.type, baseUrl: initial.baseUrl, apiKeyEnv: initial.apiKeyEnv, externalData: initial.externalData }
      : empty,
  );
  const set = (patch: Partial<ProviderInput>) => setForm((previous) => ({ ...previous, ...patch }));
  const canSave = form.name.trim() !== "" && form.baseUrl.trim() !== "" && !isBusy;

  return (
    <Dialog open onClose={onClose} fullWidth maxWidth="sm">
      <DialogTitle>{initial ? ADMIN.ai.editProvider : ADMIN.ai.newProvider}</DialogTitle>
      <DialogContent>
        <Stack spacing={2.5} sx={{ pt: 1 }}>
          <TextField label={ADMIN.ai.providerName} value={form.name} onChange={(e) => set({ name: e.target.value })} autoFocus />
          <TextField select label={ADMIN.ai.providerType} value={form.type} onChange={(e) => set({ type: e.target.value })}>
            <MenuItem value="openai_compatible">{ADMIN.ai.typeOpenAI}</MenuItem>
          </TextField>
          <TextField label={ADMIN.ai.baseUrl} value={form.baseUrl} onChange={(e) => set({ baseUrl: e.target.value })}
            placeholder="https://…/v1" />
          <TextField label={ADMIN.ai.apiKeyEnv} value={form.apiKeyEnv} onChange={(e) => set({ apiKeyEnv: e.target.value })}
            helperText={ADMIN.ai.apiKeyHint} placeholder="LLM_API_KEY" />
          <FormControlLabel label={ADMIN.ai.externalData}
            control={<Switch checked={form.externalData} onChange={(e) => set({ externalData: e.target.checked })} />} />
        </Stack>
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2 }}>
        <Button onClick={onClose}>{ADMIN.ai.cancel}</Button>
        <Button variant="contained" disabled={!canSave} onClick={() => onSave({ ...form, name: form.name.trim(), baseUrl: form.baseUrl.trim() })}>
          {ADMIN.ai.save}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
