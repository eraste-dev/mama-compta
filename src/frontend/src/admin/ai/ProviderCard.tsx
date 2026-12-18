/** Un fournisseur d'IA et ses modèles : réglages, test, retrait (FR-042). */
import DeleteOutline from "@mui/icons-material/DeleteOutline";
import EditOutlined from "@mui/icons-material/EditOutlined";
import Add from "@mui/icons-material/Add";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import Chip from "@mui/material/Chip";
import IconButton from "@mui/material/IconButton";
import Paper from "@mui/material/Paper";
import Typography from "@mui/material/Typography";
import { ADMIN } from "../../constants/texts";
import type { AiModel, AiProvider } from "../../types/admin";

interface Props {
  provider: AiProvider;
  isBusy: boolean;
  onEdit: () => void;
  onDelete: () => void;
  onAddModel: () => void;
  onEditModel: (model: AiModel) => void;
  onDeleteModel: (model: AiModel) => void;
  onTest: (model: AiModel) => void;
}

export function ProviderCard({ provider, isBusy, onEdit, onDelete, onAddModel, onEditModel, onDeleteModel, onTest }: Props) {
  return (
    <Paper variant="outlined" sx={{ p: 2.5, display: "flex", flexDirection: "column", gap: 1.5 }}>
      <Box sx={{ display: "flex", alignItems: "center", gap: 1, flexWrap: "wrap" }}>
        <Typography variant="h2">{provider.name}</Typography>
        <Chip size="small" variant="outlined" color={provider.externalData ? "warning" : "default"}
          label={provider.externalData ? ADMIN.ai.dataExternal : ADMIN.ai.dataLocal} />
        {provider.keyMissing && <Chip size="small" color="error" variant="outlined" label={ADMIN.ai.keyMissing} />}
        <Box sx={{ flex: 1 }} />
        <IconButton size="small" aria-label={`${ADMIN.ai.edit} ${provider.name}`} disabled={isBusy} onClick={onEdit}>
          <EditOutlined fontSize="small" />
        </IconButton>
        <IconButton size="small" aria-label={`${ADMIN.ai.delete} ${provider.name}`} disabled={isBusy} onClick={onDelete}>
          <DeleteOutline fontSize="small" />
        </IconButton>
      </Box>
      <Typography variant="body2" color="text.secondary" sx={{ wordBreak: "break-all" }}>
        {provider.host} · {provider.apiKeyEnv || ADMIN.ai.noKey}
      </Typography>
      {provider.models.length === 0 && <Typography variant="body2" color="text.secondary">{ADMIN.ai.noModels}</Typography>}
      {provider.models.map((model) => (
        <Box key={model.id} sx={{ display: "flex", alignItems: "center", gap: 1, flexWrap: "wrap", py: 0.5 }}>
          <Box sx={{ flex: 1, minWidth: 160 }}>
            <Typography>{model.name}</Typography>
            <Typography variant="caption" color="text.secondary">
              {ADMIN.ai.kind[model.kind]} · {model.testedAt ? ADMIN.ai.tested : ADMIN.ai.untested}
            </Typography>
          </Box>
          <Button size="small" variant="outlined" disabled={isBusy} onClick={() => onTest(model)}>{ADMIN.ai.test}</Button>
          <IconButton size="small" aria-label={`${ADMIN.ai.edit} ${model.name}`} disabled={isBusy} onClick={() => onEditModel(model)}>
            <EditOutlined fontSize="small" />
          </IconButton>
          <IconButton size="small" aria-label={`${ADMIN.ai.delete} ${model.name}`} disabled={isBusy} onClick={() => onDeleteModel(model)}>
            <DeleteOutline fontSize="small" />
          </IconButton>
        </Box>
      ))}
      <Box>
        <Button size="small" startIcon={<Add />} disabled={isBusy} onClick={onAddModel}>{ADMIN.ai.addModel}</Button>
      </Box>
    </Paper>
  );
}
