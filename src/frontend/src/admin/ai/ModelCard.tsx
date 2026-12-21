/**
 * Un modèle, en carte : son nom, son genre, où en est son test, puis tester, modifier, retirer (FR-042).
 * Toutes les cartes ont la même hauteur : le nom tient sur une ligne (le nom complet est en infobulle) et l'état
 * du test est une ligne courte. La couleur ne sert qu'au point d'état, et le texte le redit.
 */
import DeleteOutline from "@mui/icons-material/DeleteOutline";
import EditOutlined from "@mui/icons-material/EditOutlined";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import CircularProgress from "@mui/material/CircularProgress";
import IconButton from "@mui/material/IconButton";
import Paper from "@mui/material/Paper";
import Tooltip from "@mui/material/Tooltip";
import Typography from "@mui/material/Typography";
import { ADMIN } from "../../constants/texts";
import type { AiModel } from "../../types/admin";

interface Props {
  model: AiModel;
  isBusy: boolean;
  /** Le test de ce modèle est en cours : son bouton affiche une attente. */
  isTesting: boolean;
  onTest: () => void;
  onEdit: () => void;
  onDelete: () => void;
}

type Health = "fresh" | "stale" | "untested";

/** L'état du test, son texte court, son explication complète et la couleur de son point. */
function healthOf(model: AiModel): { health: Health; label: string; hint: string; dot: string } {
  const ms = String(model.latencyMs);
  if (!model.testedAt) return { health: "untested", label: ADMIN.ai.statusUntested, hint: ADMIN.ai.untestedAlert, dot: "text.disabled" };
  if (model.testFresh) return { health: "fresh", label: ADMIN.ai.statusFresh.replace("{ms}", ms), hint: ADMIN.ai.testedAlert.replace("{ms}", ms), dot: "success.main" };
  return { health: "stale", label: ADMIN.ai.statusStale.replace("{ms}", ms), hint: ADMIN.ai.staleAlert.replace("{ms}", ms), dot: "warning.main" };
}

export function ModelCard({ model, isBusy, isTesting, onTest, onEdit, onDelete }: Props) {
  const status = healthOf(model);
  return (
    <Paper variant="outlined" sx={{ p: 2, display: "flex", flexDirection: "column", gap: 1.5, minWidth: 0, bgcolor: "background.default" }}>
      <Box sx={{ minWidth: 0 }}>
        <Tooltip title={model.name} placement="top-start" enterDelay={600}>
          <Typography noWrap sx={{ fontFamily: "monospace", fontSize: 14, fontWeight: 500 }}>{model.name}</Typography>
        </Tooltip>
        <Box sx={{ display: "flex", alignItems: "center", gap: 1, mt: 0.5, minWidth: 0 }}>
          <Typography variant="caption" color="text.secondary" sx={{ flexShrink: 0 }}>{ADMIN.ai.kind[model.kind]}</Typography>
          <Box aria-hidden sx={{ width: 4, height: 4, borderRadius: "50%", bgcolor: "divider", flexShrink: 0 }} />
          <Tooltip title={status.hint} placement="bottom-start">
            <Box sx={{ display: "flex", alignItems: "center", gap: 0.75, minWidth: 0 }}>
              <Box aria-hidden sx={{ width: 8, height: 8, borderRadius: "50%", bgcolor: status.dot, flexShrink: 0 }} />
              <Typography variant="caption" color="text.secondary" noWrap>{status.label}</Typography>
            </Box>
          </Tooltip>
        </Box>
      </Box>
      <Box sx={{ display: "flex", alignItems: "center", gap: 0.5, mt: "auto" }}>
        <Button size="small" variant="outlined" color="inherit" disabled={isBusy} onClick={onTest}
          sx={{ borderColor: "divider", "&:hover": { borderColor: "primary.main", color: "primary.main" } }}
          startIcon={isTesting ? <CircularProgress size={14} /> : undefined}>
          {isTesting ? ADMIN.ai.testing : ADMIN.ai.test}
        </Button>
        <Box sx={{ flex: 1 }} />
        <IconButton size="small" aria-label={`${ADMIN.ai.edit} ${model.name}`} disabled={isBusy} onClick={onEdit}>
          <EditOutlined fontSize="small" />
        </IconButton>
        <IconButton size="small" aria-label={`${ADMIN.ai.delete} ${model.name}`} disabled={isBusy} onClick={onDelete}>
          <DeleteOutline fontSize="small" />
        </IconButton>
      </Box>
    </Paper>
  );
}
