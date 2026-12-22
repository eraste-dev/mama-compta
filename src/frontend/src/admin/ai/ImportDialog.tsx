/** Import en lot : liste des modèles du fournisseur, à cocher (tout cocher, recherche, genre deviné), ajoutés d'un coup (FR-042). */
import Button from "@mui/material/Button";
import Checkbox from "@mui/material/Checkbox";
import Chip from "@mui/material/Chip";
import CircularProgress from "@mui/material/CircularProgress";
import Dialog from "@mui/material/Dialog";
import DialogActions from "@mui/material/DialogActions";
import DialogContent from "@mui/material/DialogContent";
import DialogTitle from "@mui/material/DialogTitle";
import Divider from "@mui/material/Divider";
import List from "@mui/material/List";
import ListItemButton from "@mui/material/ListItemButton";
import ListItemIcon from "@mui/material/ListItemIcon";
import ListItemText from "@mui/material/ListItemText";
import Stack from "@mui/material/Stack";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";
import { useQuery } from "@tanstack/react-query";
import { useMemo, useState } from "react";
import { ADMIN } from "../../constants/texts";
import { fetchAvailableModels } from "../../services/adminApi";
import { guessKind } from "./guessKind";

interface Props {
  providerId: string;
  /** Modèles déjà présents : non proposés, pour ne pas créer de doublon. */
  existing: string[];
  isBusy: boolean;
  onImport: (names: string[]) => void;
  onClose: () => void;
}

const SHOWN = 100; // au-delà, la recherche affine : une liste de 300 lignes ne se lit pas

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
  const shown = matches.slice(0, SHOWN);
  const allShownPicked = shown.length > 0 && shown.every((n) => picked.includes(n));
  const somePicked = shown.some((n) => picked.includes(n));

  const toggle = (name: string) => setPicked((p) => (p.includes(name) ? p.filter((n) => n !== name) : [...p, name]));
  // « Tout » agit sur les lignes affichées : avec une recherche, on coche seulement ce qu'on voit.
  const toggleAll = () =>
    setPicked((p) => (allShownPicked ? p.filter((n) => !shown.includes(n)) : [...new Set([...p, ...shown])]));

  return (
    <Dialog open onClose={onClose} fullWidth maxWidth="sm">
      <DialogTitle>{ADMIN.ai.importTitle}</DialogTitle>
      <DialogContent>
        <Stack spacing={1.5} sx={{ pt: 1 }}>
          <TextField label={ADMIN.ai.importSearch} value={search} onChange={(e) => setSearch(e.target.value)} autoFocus />
          {listed.isLoading && (
            <Stack direction="row" spacing={1.5} alignItems="center" sx={{ py: 2 }}>
              <CircularProgress size={18} />
              <Typography color="text.secondary">{ADMIN.ai.listLoading}</Typography>
            </Stack>
          )}
          {listed.isError && <Typography color="error">{ADMIN.ai.importFailed}</Typography>}
          {listed.data && matches.length === 0 && <Typography color="text.secondary">{ADMIN.ai.importNone}</Typography>}
          {shown.length > 0 && (
            <>
              <Stack direction="row" alignItems="center" justifyContent="space-between">
                <ListItemButton dense onClick={toggleAll} sx={{ borderRadius: 1, flex: "0 1 auto", pr: 2 }}>
                  <ListItemIcon sx={{ minWidth: 36 }}>
                    <Checkbox edge="start" disableRipple tabIndex={-1} checked={allShownPicked}
                      indeterminate={somePicked && !allShownPicked} inputProps={{ "aria-label": ADMIN.ai.importAll }} />
                  </ListItemIcon>
                  <ListItemText primary={ADMIN.ai.importAll} />
                </ListItemButton>
                <Typography variant="body2" color="text.secondary" aria-live="polite">
                  {ADMIN.ai.importCount.replace("{picked}", String(picked.length)).replace("{total}", String(matches.length))}
                </Typography>
              </Stack>
              <Divider />
              <List dense disablePadding sx={{ maxHeight: 340, overflowY: "auto" }}>
                {shown.map((name) => (
                  <ListItemButton key={name} onClick={() => toggle(name)} sx={{ borderRadius: 1 }}>
                    <ListItemIcon sx={{ minWidth: 36 }}>
                      <Checkbox edge="start" disableRipple tabIndex={-1} checked={picked.includes(name)}
                        inputProps={{ "aria-label": name }} />
                    </ListItemIcon>
                    <ListItemText primary={name} primaryTypographyProps={{ sx: { wordBreak: "break-all" } }} />
                    <Chip size="small" variant="outlined" label={ADMIN.ai.kind[guessKind(name)]} />
                  </ListItemButton>
                ))}
              </List>
            </>
          )}
          {matches.length > SHOWN && (
            <Typography variant="caption" color="text.secondary">
              {ADMIN.ai.importMore.replace("{count}", String(matches.length - SHOWN))}
            </Typography>
          )}
        </Stack>
      </DialogContent>
      <DialogActions sx={{ px: 3, pb: 2 }}>
        <Button onClick={onClose}>{ADMIN.ai.cancel}</Button>
        <Button variant="contained" disabled={picked.length === 0 || isBusy} onClick={() => onImport(picked)}
          startIcon={isBusy ? <CircularProgress size={14} color="inherit" /> : undefined}>
          {ADMIN.ai.importAction.replace("{count}", String(picked.length))}
        </Button>
      </DialogActions>
    </Dialog>
  );
}
