/**
 * Ordre et recherche des modèles d'un fournisseur (FR-042).
 * Ordre : d'abord les modèles prêts (test récent), puis ceux au test ancien, puis ceux jamais testés ; dans chaque groupe,
 * les plus récemment ajoutés d'abord (un modèle sans date est le plus ancien), puis par nom pour un ordre stable.
 */
import type { AiModel, AiProvider } from "../../types/admin";

const readiness = (model: AiModel): number => (model.testFresh ? 0 : model.testedAt ? 1 : 2);
const addedAt = (model: AiModel): number => (model.createdAt ? Date.parse(model.createdAt) : 0);

/** Retourne une nouvelle liste triée ; l'originale n'est pas modifiée. */
export const sortModels = (models: AiModel[]): AiModel[] =>
  [...models].sort((a, b) => readiness(a) - readiness(b) || addedAt(b) - addedAt(a) || a.name.localeCompare(b.name));

const normalize = (text: string): string => text.trim().toLocaleLowerCase("fr");

/**
 * Garde les modèles dont le nom contient la recherche. Si la recherche vise le nom du fournisseur, tous ses modèles
 * restent. Sans recherche, rien n'est filtré.
 */
export function searchModels(provider: AiProvider, query: string): AiModel[] {
  const needle = normalize(query);
  if (needle === "" || normalize(provider.name).includes(needle)) return provider.models;
  return provider.models.filter((model) => normalize(model.name).includes(needle));
}
