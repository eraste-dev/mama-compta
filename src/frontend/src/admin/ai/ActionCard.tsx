/** Liste ordonnée d'une action : le premier modèle sert, les suivants prennent le relais (FR-043). */
import ArrowDownward from "@mui/icons-material/ArrowDownward";
import ArrowUpward from "@mui/icons-material/ArrowUpward";
import DeleteOutline from "@mui/icons-material/DeleteOutline";
import Autocomplete from "@mui/material/Autocomplete";
import Box from "@mui/material/Box";
import Chip from "@mui/material/Chip";
import IconButton from "@mui/material/IconButton";
import Paper from "@mui/material/Paper";
import TextField from "@mui/material/TextField";
import Typography from "@mui/material/Typography";
import { useConfirm } from "material-ui-confirm";
import { ADMIN } from "../../constants/texts";
import type { AiAction, AiProvider } from "../../types/admin";

interface Props {
  action: AiAction;
  providers: AiProvider[];
  isBusy: boolean;
  onChange: (modelIds: string[], accepts: boolean) => void;
}

/** Les modèles du bon genre, hors liste, et locaux si l'action l'exige. */
function candidates(action: AiAction, providers: AiProvider[]) {
  const used = new Set(action.chain.map((item) => item.modelId));
  return providers
    .filter((provider) => !action.localOnly || !provider.externalData)
    .flatMap((provider) => provider.models.filter((m) => m.kind === action.kind && !used.has(m.id)).map((m) => ({ provider, model: m })));
}

export function ActionCard({ action, providers, isBusy, onChange }: Props) {
  const confirm = useConfirm();
  const info = ADMIN.ai.action[action.action];
  const ids = action.chain.map((item) => item.modelId);
  const options = candidates(action, providers);

  /** Un modèle en ligne ne s'ajoute qu'après un accord coché (NFR-007). */
  const submit = async (next: string[], external: boolean) => {
    if (external) {
      const { confirmed } = await confirm({
        title: ADMIN.confirmTitle, description: ADMIN.confirmBody, acknowledgement: ADMIN.confirmCheck,
        confirmationText: ADMIN.confirm, cancellationText: ADMIN.cancel,
      });
      if (!confirmed) return;
    }
    onChange(next, external);
  };
  const move = (index: number, by: number) => {
    const next = [...ids];
    [next[index], next[index + by]] = [next[index + by]!, next[index]!];
    void submit(next, false);
  };
  const add = (id: string) => {
    const picked = options.find((o) => o.model.id === id);
    void submit([...ids, id], picked?.provider.externalData ?? false);
  };

  return (
    <Paper variant="outlined" sx={{ p: 2.5, display: "flex", flexDirection: "column", gap: 1.5 }}>
      <Box sx={{ display: "flex", alignItems: "center", gap: 1, flexWrap: "wrap" }}>
        <Typography variant="h2" sx={{ flex: 1 }}>{info.title}</Typography>
        {action.localOnly && <Chip size="small" variant="outlined" label={ADMIN.ai.localOnly} />}
      </Box>
      <Typography variant="body2" color="text.secondary">{info.hint}</Typography>
      {action.chain.length === 0 && (
        <Typography variant="body2" color="text.secondary">
          {action.action === "understanding" ? ADMIN.ai.emptyRules : ADMIN.ai.emptyOff}
        </Typography>
      )}
      {action.chain.map((item, index) => (
        <Box key={item.modelId} sx={{ display: "flex", alignItems: "center", gap: 1, py: 0.5 }}>
          <Typography variant="body2" color="text.secondary" sx={{ width: 24 }}>{index + 1}</Typography>
          <Box sx={{ flex: 1, minWidth: 0 }}>
            <Typography noWrap>{item.modelName}</Typography>
            <Typography variant="caption" color="text.secondary">
              {item.providerName} · {index === 0 ? ADMIN.ai.first : ADMIN.ai.backup}
              {item.externalData ? ` · ${ADMIN.ai.online}` : ""}
            </Typography>
          </Box>
          <IconButton size="small" aria-label={ADMIN.ai.moveUp} disabled={isBusy || index === 0} onClick={() => move(index, -1)}>
            <ArrowUpward fontSize="small" />
          </IconButton>
          <IconButton size="small" aria-label={ADMIN.ai.moveDown} disabled={isBusy || index === ids.length - 1} onClick={() => move(index, 1)}>
            <ArrowDownward fontSize="small" />
          </IconButton>
          <IconButton size="small" aria-label={ADMIN.ai.remove} disabled={isBusy}
            onClick={() => void submit(ids.filter((id) => id !== item.modelId), false)}>
            <DeleteOutline fontSize="small" />
          </IconButton>
        </Box>
      ))}
      {/* Recherche dans la liste : avec des dizaines de modèles importés, un menu simple ne se lit plus. */}
      <Autocomplete size="small" options={options} value={null} blurOnSelect clearOnBlur disabled={isBusy || options.length === 0}
        groupBy={(o) => o.provider.name} noOptionsText={ADMIN.ai.addNone}
        getOptionLabel={(o) => `${o.model.name} · ${o.provider.name}`}
        isOptionEqualToValue={(a, b) => a.model.id === b.model.id}
        onChange={(_, picked) => picked && add(picked.model.id)}
        renderOption={(props, o) => (
          <li {...props} key={o.model.id}>
            {o.model.name}{o.model.testFresh ? "" : ` (${ADMIN.ai.toTest})`}
          </li>
        )}
        renderInput={(params) => (
          <TextField {...params} label={ADMIN.ai.add} helperText={options.length === 0 ? ADMIN.ai.addNone : undefined} />
        )} />
    </Paper>
  );
}
