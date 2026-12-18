/** Fournisseurs d'IA : réglages des fournisseurs et modèles, puis liste ordonnée de chaque action (FR-042, FR-043). */
import Add from "@mui/icons-material/Add";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import CircularProgress from "@mui/material/CircularProgress";
import Typography from "@mui/material/Typography";
import { useConfirm } from "material-ui-confirm";
import { useState } from "react";
import { ADMIN } from "../../constants/texts";
import type { AiModel, AiProvider } from "../../types/admin";
import { ActionCard } from "./ActionCard";
import { ModelDialog } from "./ModelDialog";
import { ProviderCard } from "./ProviderCard";
import { ProviderDialog } from "./ProviderDialog";
import { useAi } from "./useAi";

/** Quelle fenêtre est ouverte ; `null` : aucune. */
type Editing =
  | { kind: "provider"; provider?: AiProvider }
  | { kind: "model"; provider: AiProvider; model?: AiModel }
  | null;

export function AiView({ onSessionLost }: { onSessionLost: () => void }) {
  const ai = useAi(onSessionLost);
  const confirm = useConfirm();
  const [editing, setEditing] = useState<Editing>(null);
  const { data, isError } = ai.view;
  if (isError) onSessionLost();
  const close = () => setEditing(null);

  const ask = async (title: string, description: string) =>
    (await confirm({ title, description, confirmationText: ADMIN.ai.delete, cancellationText: ADMIN.ai.cancel })).confirmed;

  return (
    <Box sx={{ display: "flex", flexDirection: "column", gap: 3, maxWidth: 1200 }}>
      <Box>
        <Typography component="h1" variant="h1">{ADMIN.providersTitle}</Typography>
        <Typography color="text.secondary" sx={{ mt: 0.5 }}>{ADMIN.providersHint}</Typography>
      </Box>
      {!data && <CircularProgress aria-label={ADMIN.loading} />}
      {data && (
        <>
          <Box component="section" sx={{ display: "flex", flexDirection: "column", gap: 2 }}>
            <Box>
              <Typography component="h2" variant="h2">{ADMIN.ai.actionsTitle}</Typography>
              <Typography variant="body2" color="text.secondary">{ADMIN.ai.actionsHint}</Typography>
            </Box>
            <Box sx={{ display: "grid", gap: 2, gridTemplateColumns: "repeat(auto-fill, minmax(340px, 1fr))" }}>
              {data.actions.map((action) => (
                <ActionCard key={action.action} action={action} providers={data.providers} isBusy={ai.isBusy}
                  onChange={(ids, accepts) => ai.chain.mutate({ action: action.action, ids, accepts })} />
              ))}
            </Box>
          </Box>
          <Box component="section" sx={{ display: "flex", flexDirection: "column", gap: 2 }}>
            <Box sx={{ display: "flex", alignItems: "center", gap: 2 }}>
              <Typography component="h2" variant="h2" sx={{ flex: 1 }}>{ADMIN.ai.providersTitle}</Typography>
              <Button variant="contained" startIcon={<Add />} disabled={ai.isBusy} onClick={() => setEditing({ kind: "provider" })}>
                {ADMIN.ai.newProvider}
              </Button>
            </Box>
            <Box sx={{ display: "grid", gap: 2, gridTemplateColumns: "repeat(auto-fill, minmax(340px, 1fr))" }}>
              {data.providers.map((provider) => (
                <ProviderCard key={provider.id} provider={provider} isBusy={ai.isBusy}
                  onEdit={() => setEditing({ kind: "provider", provider })}
                  onDelete={() => void ask(ADMIN.ai.deleteProviderTitle, ADMIN.ai.deleteProviderBody)
                    .then((ok) => ok && ai.removeProvider.mutate(provider.id))}
                  onAddModel={() => setEditing({ kind: "model", provider })}
                  onEditModel={(model) => setEditing({ kind: "model", provider, model })}
                  onDeleteModel={(model) => void ask(ADMIN.ai.deleteModelTitle, model.name)
                    .then((ok) => ok && ai.removeModel.mutate(model.id))}
                  onTest={(model) => ai.test.mutate({ id: model.id, name: model.name })} />
              ))}
            </Box>
          </Box>
        </>
      )}
      {editing?.kind === "provider" && (
        <ProviderDialog types={data?.types ?? []} initial={editing.provider} isBusy={ai.isBusy} onClose={close}
          onSave={(input) => ai.provider.mutate({ input, id: editing.provider?.id }, { onSuccess: close })} />
      )}
      {editing?.kind === "model" && (
        <ModelDialog providerId={editing.provider.id} initial={editing.model} isBusy={ai.isBusy} onClose={close}
          onSave={(input) => ai.model.mutate({ providerId: editing.provider.id, input, id: editing.model?.id }, { onSuccess: close })} />
      )}
    </Box>
  );
}
