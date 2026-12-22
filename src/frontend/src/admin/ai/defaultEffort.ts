/**
 * Effort de raisonnement proposé à la création d'un modèle (FR-042).
 * Pourquoi : sans réglage, un petit modèle local « réfléchit » (mesuré le 21/12 : 9 à 26 s au lieu de 1 à 2 s
 * pour lire une phrase) et dépasse le délai. Pour un fournisseur dont les données restent sur la machine, on propose
 * donc « none » aux modèles de dialogue ; pour un fournisseur en ligne on ne propose rien, car certains refusent « none ».
 */
import type { ModelKind } from "../../types/admin";

export const defaultEffort = (kind: ModelKind, providerIsLocal: boolean): string =>
  kind === "text" && providerIsLocal ? "none" : "";
