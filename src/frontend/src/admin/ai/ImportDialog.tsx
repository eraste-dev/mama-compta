/** Import en lot : liste des modèles du fournisseur, à cocher, ajoutés d'un coup (FR-042). */
import Button from "@mui/material/Button";
import Checkbox from "@mui/material/Checkbox";
import Dialog from "@mui/material/Dialog";
import DialogActions from "@mui/material/DialogActions";
import DialogContent from "@mui/material/DialogContent";
import DialogTitle from "@mui/material/DialogTitle";
import FormControlLabel from "@mui/material/FormControlLabel";
import Stack from "@mui/material/Stack";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";
import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { ADMIN } from "../../constants/texts";
import { fetchAvailableModels } from "../../services/adminApi";

interface Props {
  providerId: string;
  /** Modèles déjà présents : non proposés, pour ne pas créer de doublon. */
  existing: string[];
  isBusy: boolean;
  onImport: (names: string[]) => void;
  onClose: () => void;
}

const SHOWN = 100; // au-delà, la recherche affine : une liste de 300 cases ne se lit pas

export function ImportDialog({ providerId, existing, isBusy, onImport, onClose }: Props) {
  const [search, setSearch] = useState("");
  const [picked, setPicked] = useState<string[]>([]);
  const listed = useQuery({
    queryKey: ["admin", "available-models", providerId], queryFn: () => fetchAvailableModels(providerId),
    retry: false, staleTime: 60_000,
  });
  const matches = useMemo(() => {
    const needle = search.trim().toLowerCase();
    return (listed.data ?? []).filter((n) => !existing.includes(n) && n.toLowerCase().includes(needle));
  }, [listed.data, existing, search]);
  const toggle = (name: string) =>
    setPicked((p) => (p.includes(name) ? p.filter((n) => n !== name) : [...p, name]));

  return (
    <Dialog open onClose={onClose} fullWidth maxWidth="sm">
      <DialogTitle>{ADMIN.ai.importTitle}</DialogTitle>
      <DialogContent>
        <Stack spacing={1.5} sx={{ pt: 1 }}>
          <TextField label={ADMIN.ai.importSearch} value={search} onChange={(e) => setSearch(e.target.value)} autoFocus />
          {listed.isLoading && <Typography color="text.secondary">{ADMIN.ai.listLoading}</Typography>}
          {listed.isError && <Typography color="error">{ADMIN.ai.importFailed}</Typography>}
          {listed.data && matches.length === 0 && <Typography color="text.secondary">{ADMIN.ai.importNone}</Typography>}
          <Stack sx={{ maxHeight: 360, overflowY: "auto" }}>
            {matches.slice(0, SHOWN).map((name) => (
              <FormControlLabel key={name} label={name}
                control={<Checkbox checked={picked.includes(name)} onChange={() => toggle(name)} />} />
            ))}
          </Stack>
          {matches.length > SHOWN && (
            <Typography variant="caption" color="text.secondary">
              {ADMIN.ai.importMore.replace("{count}", String(matches.length - SHOWN))}
            </Typography>
          )}
        </Stack>
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2 }}>
        <Button onClick={onClose}>{ADMIN.ai.cancel}</Button>
        <Button variant="contained" disabled={picked.length === 0 || isBusy} onClick={() => onImport(picked)}>
          {ADMIN.ai.importAction.replace("{count}", String(picked.length))}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
