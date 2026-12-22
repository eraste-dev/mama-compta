/** Lecture et gestes de la configuration des fournisseurs d'IA, avec le message qui en résulte (FR-042, FR-043). */
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ADMIN } from "../../constants/texts";
import {
  AdminError,
  deleteModel,
  deleteProvider,
  fetchAi,
  saveModel,
  saveProvider,
  setChain,
  testModel,
} from "../../services/adminApi";
import { defaultEffort } from "./defaultEffort";
import { guessKind } from "./guessKind";
import type { ActionName, ModelInput, ProviderInput } from "../../types/admin";
import { explain } from "../shared/explain";
import { useNotify } from "../shared/useNotify";

const TEST_TEXTS = { ok: ADMIN.testOk, unreachable: ADMIN.testUnreachable, unexpected: ADMIN.testUnexpected };

export function useAi(onSessionLost: () => void) {
  const queryClient = useQueryClient();
  const notify = useNotify();
  const view = useQuery({ queryKey: ["admin", "ai"], queryFn: fetchAi, retry: false });
  const refresh = () => queryClient.invalidateQueries({ queryKey: ["admin"] });
  const fail = (error: unknown) => {
    if (error instanceof AdminError && error.status === 401) onSessionLost();
    notify({ severity: "error", text: explain(error) });
  };
  const done = (text: string) => () => {
    notify({ severity: "success", text });
    void refresh();
  };

  const provider = useMutation({
    mutationFn: ({ input, id }: { input: ProviderInput; id?: string }) => saveProvider(input, id),
    onSuccess: done(ADMIN.ai.saved),
    onError: fail,
  });
  const removeProvider = useMutation({ mutationFn: deleteProvider, onSuccess: done(ADMIN.ai.removed), onError: fail });
  const model = useMutation({
    mutationFn: ({ providerId, input, id }: { providerId: string; input: ModelInput; id?: string }) =>
      saveModel(providerId, input, id),
    onSuccess: done(ADMIN.ai.saved),
    onError: fail,
  });
  // Import en lot : un par un (le serveur n'a pas de route groupée), un seul message à la fin.
  const importModels = useMutation({
    mutationFn: async ({ providerId, names, isLocal }: { providerId: string; names: string[]; isLocal: boolean }) => {
      let added = 0;
      for (const name of names) {
        try {
          const kind = guessKind(name);
          await saveModel(providerId, { name, kind, reasoningEffort: defaultEffort(kind, isLocal) });
          added += 1;
        } catch (error) {
          if (!(error instanceof AdminError && error.code === "duplicate")) throw error; // déjà là : on ignore
        }
      }
      return added;
    },
    onSuccess: (count) => done(ADMIN.ai.imported.replace("{count}", String(count)))(),
    onError: (error) => { fail(error); void refresh(); },
  });
  const removeModel = useMutation({ mutationFn: deleteModel, onSuccess: done(ADMIN.ai.removed), onError: fail });
  const test = useMutation({
    mutationFn: ({ id }: { id: string; name: string }) => testModel(id),
    onSuccess: (result, { name }) => {
      const text = result.detail === "ok" ? `${TEST_TEXTS.ok} (${result.latencyMs} ms)` : TEST_TEXTS[result.detail];
      notify({ severity: result.ok ? "success" : "error", text: `${name} : ${text}` });
      void refresh();
    },
    onError: fail,
  });
  const chain = useMutation({
    mutationFn: ({ action, ids, accepts }: { action: ActionName; ids: string[]; accepts: boolean }) =>
      setChain(action, ids, accepts),
    onSuccess: done(ADMIN.ai.listSaved),
    onError: fail,
  });

  const isBusy = [provider, removeProvider, model, importModels, removeModel, test, chain].some((m) => m.isPending);
  return { view, provider, removeProvider, model, importModels, removeModel, test, chain, isBusy };
}

export type AiActions = ReturnType<typeof useAi>;
