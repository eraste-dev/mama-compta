/** Un fournisseur d'IA et ses modèles : réglages, test, retrait (FR-042). */
import DeleteOutline from "@mui/icons-material/DeleteOutline";
import EditOutlined from "@mui/icons-material/EditOutlined";
import CloudDownloadOutlined from "@mui/icons-material/CloudDownloadOutlined";
import Add from "@mui/icons-material/Add";
import Alert from "@mui/material/Alert";
import CircularProgress from "@mui/material/CircularProgress";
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

export function ProviderCard({ provider, isBusy, testingId, onEdit, onDelete, onAddModel, onImport, onEditModel, onDeleteModel, onTest }: Props) {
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
        {provider.host}{provider.hasKey ? "" : ` · ${provider.apiKeyEnv || ADMIN.ai.noKey}`}
      </Typography>
      {provider.models.length === 0 && <Typography variant="body2" color="text.secondary">{ADMIN.ai.noModels}</Typography>}
      {/* Liste bornée : un fournisseur importé en lot peut avoir des dizaines de modèles. */}
      <Box sx={{ maxHeight: 420, overflowY: "auto", display: "flex", flexDirection: "column", gap: 1, pr: 0.5 }}>
        {provider.models.map((model) => (
          // Une carte par modèle, incrustée dans celle du fournisseur : le liseré dit d'un coup d'œil s'il est prêt.
          <Paper key={model.id} variant="outlined" sx={{
            p: 1.5, display: "flex", flexDirection: "column", gap: 1, bgcolor: "background.default",
            borderLeft: 4, borderLeftColor: model.testFresh ? "success.main" : "warning.main",
          }}>
            <Box sx={{ display: "flex", alignItems: "center", gap: 0.5 }}>
              <Box sx={{ flex: 1, minWidth: 0 }}>
                <Typography sx={{ wordBreak: "break-all" }}>{model.name}</Typography>
                <Chip size="small" variant="outlined" label={ADMIN.ai.kind[model.kind]} sx={{ mt: 0.5 }} />
              </Box>
              <Button size="small" variant="outlined" disabled={isBusy} onClick={() => onTest(model)}
                startIcon={testingId === model.id ? <CircularProgress size={14} /> : undefined}>
                {testingId === model.id ? ADMIN.ai.testing : ADMIN.ai.test}
              </Button>
              <IconButton size="small" aria-label={`${ADMIN.ai.edit} ${model.name}`} disabled={isBusy} onClick={() => onEditModel(model)}>
                <EditOutlined fontSize="small" />
              </IconButton>
              <IconButton size="small" aria-label={`${ADMIN.ai.delete} ${model.name}`} disabled={isBusy} onClick={() => onDeleteModel(model)}>
                <DeleteOutline fontSize="small" />
              </IconButton>
            </Box>
            <Alert severity={model.testFresh ? "success" : "warning"} sx={{ py: 0 }}>
              {!model.testedAt ? ADMIN.ai.untestedAlert
                : (model.testFresh ? ADMIN.ai.testedAlert : ADMIN.ai.staleAlert).replace("{ms}", String(model.latencyMs))}
            </Alert>
          </Paper>
        ))}
      </Box>
      <Box sx={{ display: "flex", gap: 1, flexWrap: "wrap" }}>
        <Button size="small" startIcon={<Add />} disabled={isBusy} onClick={onAddModel}>{ADMIN.ai.addModel}</Button>
        <Button size="small" startIcon={<CloudDownloadOutlined />} disabled={isBusy} onClick={onImport}>{ADMIN.ai.importModels}</Button>
      </Box>
    </Paper>
  );
}
