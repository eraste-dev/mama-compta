/**
 * Message passager (notistack) : remplace les encadrés posés dans la page, qui déplaçaient
 * la mise en page et n'en montraient qu'un à la fois.
 * Pattern : Adapter (cache la bibliothèque derrière un `Notice`).
 */
import { useSnackbar } from "notistack";
import { useCallback } from "react";
import type { Notice } from "../../types/admin";

/** @returns une fonction qui affiche un message de succès, d'erreur ou d'information. */
export function useNotify(): (notice: Notice) => void {
  const { enqueueSnackbar } = useSnackbar();
  return useCallback((notice) => void enqueueSnackbar(notice.text, { variant: notice.severity }), [enqueueSnackbar]);
}
