/** Fournisseurs d'IA : réglages des fournisseurs et modèles, puis liste ordonnée de chaque action (FR-042, FR-043). */
import Add from "@mui/icons-material/Add";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import Tab from "@mui/material/Tab";
import Tabs from "@mui/material/Tabs";
import CircularProgress from "@mui/material/CircularProgress";
import Typography from "@mui/material/Typography";
import { useConfirm } from "material-ui-confirm";
import { useState } from "react";
import { ADMIN } from "../../constants/texts";
import type { AiModel, AiProvider } from "../../types/admin";
import { ActionCard } from "./ActionCard";
import { ImportDialog } from "./ImportDialog";
import { ModelDialog } from "./ModelDialog";
import { ModelSearch } from "./ModelSearch";
import { searchModels, sortModels } from "./modelOrder";
import { ProviderRow } from "./ProviderRow";
import { ProviderDialog } from "./ProviderDialog";
import { useAi } from "./useAi";

/** Quelle fenêtre est ouverte ; `null` : aucune. */
type Editing =
  | { kind: "provider"; provider?: AiProvider }
  | { kind: "model"; provider: AiProvider; model?: AiModel }
  | { kind: "import"; provider: AiProvider }
  | null;

export function AiView({ onSessionLost }: { onSessionLost: () => void }) {
  const ai = useAi(onSessionLost);
  const confirm = useConfirm();
  const [editing, setEditing] = useState<Editing>(null);
  const [tab, setTab] = useState<"actions" | "providers">("actions");
  const [query, setQuery] = useState("");
  const { data, isError } = ai.view;
  if (isError) onSessionLost();
  const close = () => setEditing(null);
  // Chaque fournisseur montre ses modèles triés (prêts d'abord, puis les plus récents) et filtrés par la recherche.
  // Les actions (modifier, importer…) gardent le fournisseur d'origine : l'import compare avec TOUS ses modèles.
  const rows = (data?.providers ?? [])
    .map((provider) => ({ provider, models: sortModels(searchModels(provider, query)) }))
    .filter(({ models }) => query.trim() === "" || models.length > 0);

  const ask = async (title: string, description: string) =>
    (await confirm({ title, description, confirmationText: ADMIN.ai.delete, cancellationText: ADMIN.ai.cancel })).confirmed;

  return (
    <Box sx={{ display: "flex", flexDirection: "column", gap: 3, maxWidth: 1200 }}>
      <Box>
        <Typography component="h1" variant="h1">{ADMIN.providersTitle}</Typography>
        <Typography color="text.secondary" sx={{ mt: 0.5 }}>{ADMIN.providersHint}</Typography>
      </Box>
      <Tabs value={tab} onChange={(_, next: "actions" | "providers") => setTab(next)} aria-label={ADMIN.providersTitle}>
        <Tab value="actions" label={ADMIN.ai.actionsTitle} id="ai-tab-actions" aria-controls="ai-panel-actions" />
        <Tab value="providers" label={ADMIN.ai.providersTitle} id="ai-tab-providers" aria-controls="ai-panel-providers" />
      </Tabs>
      {!data && <CircularProgress aria-label={ADMIN.loading} />}
      {data && tab === "actions" && (
          <Box component="section" role="tabpanel" id="ai-panel-actions" aria-labelledby="ai-tab-actions" sx={{ display: "flex", flexDirection: "column", gap: 2 }}>
            <Typography variant="body2" color="text.secondary">{ADMIN.ai.actionsHint}</Typography>
            <Box sx={{ display: "grid", gap: 2, gridTemplateColumns: "repeat(auto-fill, minmax(340px, 1fr))" }}>
              {data.actions.map((action) => (
                <ActionCard key={action.action} action={action} providers={data.providers} isBusy={ai.isBusy}
                  onChange={(ids, accepts) => ai.chain.mutate({ action: action.action, ids, accepts })} />
              ))}
            </Box>
          </Box>
      )}
      {data && tab === "providers" && (
          <Box component="section" role="tabpanel" id="ai-panel-providers" aria-labelledby="ai-tab-providers"
            sx={{ display: "flex", flexDirection: "column", gap: 2 }}>
            <Box sx={{ display: "flex", alignItems: "center", gap: 2, justifyContent: "space-between", flexWrap: "wrap" }}>
              <ModelSearch value={query} onChange={setQuery} />
              <Button variant="contained" startIcon={<Add />} disabled={ai.isBusy} onClick={() => setEditing({ kind: "provider" })}>
                {ADMIN.ai.newProvider}
              </Button>
            </Box>
            <Box sx={{ display: "flex", flexDirection: "column", gap: 2 }}>
              {query.trim() !== "" && rows.length === 0 && (
                <Typography color="text.secondary">{ADMIN.ai.noMatch}</Typography>
              )}
              {rows.map(({ provider, models }) => (
                <ProviderRow key={provider.id} provider={{ ...provider, models }} isBusy={ai.isBusy}
                  testingId={ai.test.isPending ? ai.test.variables?.id : undefined}
                  onEdit={() => setEditing({ kind: "provider", provider })}
                  onDelete={() => void ask(ADMIN.ai.deleteProviderTitle, ADMIN.ai.deleteProviderBody)
                    .then((ok) => ok && ai.removeProvider.mutate(provider.id))}
                  onAddModel={() => setEditing({ kind: "model", provider })}
                  onImport={() => setEditing({ kind: "import", provider })}
                  onEditModel={(model) => setEditing({ kind: "model", provider, model })}
                  onDeleteModel={(model) => void ask(ADMIN.ai.deleteModelTitle, model.name)
                    .then((ok) => ok && ai.removeModel.mutate(model.id))}
                  onTest={(model) => ai.test.mutate({ id: model.id, name: model.name })} />
              ))}
            </Box>
          </Box>
      )}
      {editing?.kind === "provider" && (
        <ProviderDialog types={data?.types ?? []} keyStorage={data?.keyStorage ?? false} initial={editing.provider} isBusy={ai.isBusy} onClose={close}
          onSave={(input) => ai.provider.mutate({ input, id: editing.provider?.id }, { onSuccess: close })} />
      )}
      {editing?.kind === "import" && (
        <ImportDialog providerId={editing.provider.id} existing={editing.provider.models.map((m) => m.name)}
          isBusy={ai.isBusy} onClose={close}
          onImport={(names) => ai.importModels.mutate({ providerId: editing.provider.id, names, isLocal: !editing.provider.externalData }, { onSuccess: close })} />
      )}
      {editing?.kind === "model" && (
        <ModelDialog providerId={editing.provider.id} isLocal={!editing.provider.externalData} initial={editing.model} isBusy={ai.isBusy} onClose={close}
          onSave={(input) => ai.model.mutate({ providerId: editing.provider.id, input, id: editing.model?.id }, { onSuccess: close })} />
      )}
    </Box>
  );
}
