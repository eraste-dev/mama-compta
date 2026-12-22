/**
 * Un fournisseur d'IA sur une seule ligne : à gauche son identité et ses réglages, à droite ses modèles côte à côte
 * (FR-042). Une ligne par fournisseur : on compare d'un regard, et un fournisseur importé en lot ne s'étire pas en hauteur.
 */
import Add from "@mui/icons-material/Add";
import CloudDownloadOutlined from "@mui/icons-material/CloudDownloadOutlined";
import DeleteOutline from "@mui/icons-material/DeleteOutline";
import EditOutlined from "@mui/icons-material/EditOutlined";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import Chip from "@mui/material/Chip";
import IconButton from "@mui/material/IconButton";
import Paper from "@mui/material/Paper";
import Typography from "@mui/material/Typography";
import { ADMIN } from "../../constants/texts";
import type { AiModel, AiProvider } from "../../types/admin";
import { ModelCard } from "./ModelCard";

interface Props {
  provider: AiProvider;
  isBusy: boolean;
  /** Modèle dont le test est en cours : son bouton affiche une attente. */
  testingId?: string;
  onEdit: () => void;
  onDelete: () => void;
  onAddModel: () => void;
  onImport: () => void;
  onEditModel: (model: AiModel) => void;
  onDeleteModel: (model: AiModel) => void;
  onTest: (model: AiModel) => void;
}

export function ProviderRow({ provider, isBusy, testingId, onEdit, onDelete, onAddModel, onImport, onEditModel, onDeleteModel, onTest }: Props) {
  return (
    <Paper variant="outlined" sx={{ p: 2.5, display: "grid", gap: 2.5, gridTemplateColumns: { xs: "1fr", md: "280px 1fr" }, alignItems: "start" }}>
      <Box sx={{ display: "flex", flexDirection: "column", gap: 1 }}>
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
          {provider.host}{provider.hasKey ? "" : ` · ${provider.apiKeyEnv || ADMIN.ai.noKey}`}
        </Typography>
        <Box sx={{ display: "flex", gap: 1, flexWrap: "wrap" }}>
          <Button size="small" startIcon={<Add />} disabled={isBusy} onClick={onAddModel}>{ADMIN.ai.addModel}</Button>
          <Button size="small" startIcon={<CloudDownloadOutlined />} disabled={isBusy} onClick={onImport}>{ADMIN.ai.importModels}</Button>
        </Box>
      </Box>
      {provider.models.length === 0 ? (
        <Typography variant="body2" color="text.secondary">{ADMIN.ai.noModels}</Typography>
      ) : (
        // Zone bornée : un fournisseur importé en lot peut avoir des dizaines de modèles.
        <Box sx={{ display: "grid", gap: 2, gridTemplateColumns: "repeat(auto-fill, minmax(260px, 1fr))", maxHeight: 360, overflowY: "auto", pr: 0.5 }}>
          {provider.models.map((model) => (
            <ModelCard key={model.id} model={model} isBusy={isBusy} isTesting={testingId === model.id}
              onTest={() => onTest(model)} onEdit={() => onEditModel(model)} onDelete={() => onDeleteModel(model)} />
          ))}
        </Box>
      )}
    </Paper>
  );
}
