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
import type { AiProvider, ProviderInput, ProviderType } from "../../types/admin";

interface Props {
  /** Modèles de fournisseurs lus en base : ils préremplissent le formulaire. */
  types: ProviderType[];
  /** La saisie des clés est possible (clé maître sur le serveur) ; sinon le champ est désactivé. */
  keyStorage: boolean;
  /** Fournisseur à modifier ; absent : création. */
  initial?: AiProvider;
  isBusy: boolean;
  onSave: (input: ProviderInput) => void;
  onClose: () => void;
}

const GENERIC = "generic";

/** Retrouve le type d'un fournisseur existant d'après son adresse ; sinon le générique. */
const typeOf = (types: ProviderType[], baseUrl: string): string =>
  types.find((t) => t.baseUrl !== "" && t.baseUrl === baseUrl.replace(/\/+$/, ""))?.id ?? GENERIC;

export function ProviderDialog({ types, keyStorage, initial, isBusy, onSave, onClose }: Props) {
  const first = types[0];
  const empty: ProviderInput = {
    name: first?.id === GENERIC ? "" : (first?.id ?? ""), type: "openai_compatible", baseUrl: first?.baseUrl ?? "",
    apiKeyEnv: first?.apiKeyEnv ?? "", externalData: first?.externalData ?? false,
  };
  const [form, setForm] = useState<ProviderInput>(
    initial
      ? { name: initial.name, type: initial.type, baseUrl: initial.baseUrl, apiKeyEnv: initial.apiKeyEnv, externalData: initial.externalData }
      : empty,
  );
  // Tant que le nom n'est pas tapé à la main, il suit le type choisi.
  const [nameTyped, setNameTyped] = useState(Boolean(initial));
  const [preset, setPreset] = useState(initial ? typeOf(types, initial.baseUrl) : (first?.id ?? GENERIC));
  const pick = (id: string) => {
    const chosen = types.find((t) => t.id === id);
    if (!chosen) return;
    setPreset(id);
    setForm((previous) => ({
      ...previous, baseUrl: chosen.baseUrl, apiKeyEnv: chosen.apiKeyEnv, externalData: chosen.externalData,
      name: nameTyped ? previous.name : (id === GENERIC ? "" : id), // l'identifiant du type est un nom valide
    }));
  };
  const [apiKey, setApiKey] = useState(""); // en mémoire du formulaire seulement, jamais relue du serveur
  const [clearKey, setClearKey] = useState(false);
  const set = (patch: Partial<ProviderInput>) => setForm((previous) => ({ ...previous, ...patch }));
  const canSave = form.name.trim() !== "" && form.baseUrl.trim() !== "" && !isBusy;

  return (
    <Dialog open onClose={onClose} fullWidth maxWidth="sm">
      <DialogTitle>{initial ? ADMIN.ai.editProvider : ADMIN.ai.newProvider}</DialogTitle>
      <DialogContent>
        <Stack spacing={2.5} sx={{ pt: 1 }}>
          <TextField select label={ADMIN.ai.providerType} value={preset} onChange={(e) => pick(e.target.value)}
            helperText={initial ? undefined : ADMIN.ai.presetHint}>
            {types.map((t) => <MenuItem key={t.id} value={t.id}>{t.label}</MenuItem>)}
          </TextField>
          <TextField label={ADMIN.ai.providerName} value={form.name} onChange={(e) => { setNameTyped(true); set({ name: e.target.value }); }}
            helperText={ADMIN.ai.nameHint} autoFocus />
          <TextField label={ADMIN.ai.baseUrl} value={form.baseUrl} onChange={(e) => set({ baseUrl: e.target.value })}
            placeholder="https://…/v1" />
          <TextField label={ADMIN.ai.apiKey} type="password" value={apiKey} disabled={!keyStorage || clearKey}
            onChange={(e) => setApiKey(e.target.value)} autoComplete="new-password"
            inputProps={{ autoCapitalize: "off", spellCheck: false }}
            placeholder={initial?.hasKey ? ADMIN.ai.apiKeyKept : undefined}
            helperText={!keyStorage ? ADMIN.ai.apiKeyOff : initial?.hasKey ? ADMIN.ai.apiKeySavedHint : ADMIN.ai.apiKeyHintNew} />
          {initial?.hasKey && keyStorage && (
            <FormControlLabel label={ADMIN.ai.clearKey}
              control={<Switch checked={clearKey} onChange={(e) => { setClearKey(e.target.checked); setApiKey(""); }} />} />
          )}
          <TextField label={ADMIN.ai.apiKeyEnv} value={form.apiKeyEnv} onChange={(e) => set({ apiKeyEnv: e.target.value })}
            helperText={ADMIN.ai.apiKeyHint} placeholder="LLM_API_KEY" />
          <FormControlLabel label={ADMIN.ai.externalData}
            control={<Switch checked={form.externalData} onChange={(e) => set({ externalData: e.target.checked })} />} />
        </Stack>
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2 }}>
        <Button onClick={onClose}>{ADMIN.ai.cancel}</Button>
        <Button variant="contained" disabled={!canSave} onClick={() => onSave({
          ...form, name: form.name.trim(), baseUrl: form.baseUrl.trim(),
          ...(apiKey ? { apiKey } : {}), ...(clearKey ? { clearKey } : {}),
        })}>
          {ADMIN.ai.save}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
