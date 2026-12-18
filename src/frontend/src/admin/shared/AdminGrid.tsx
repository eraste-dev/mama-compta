/**
 * Tableau commun du back-office (MUI X DataGrid, version gratuite) : tri, pagination, recherche,
 * colonnes masquables et export CSV, en français, au thème sombre de l'administration.
 * Pourquoi : les trois écrans refaisaient chacun un tableau sans tri ni pagination.
 * Pattern : Adapter (un seul endroit connaît la bibliothèque de tableau).
 */
import { DataGrid, type DataGridProps } from "@mui/x-data-grid";
import { frFR } from "@mui/x-data-grid/locales";

const PAGE_SIZES = [10, 25, 50];

/** Mêmes réglages partout ; chaque écran ne donne que ses lignes et ses colonnes. */
export function AdminGrid(props: DataGridProps) {
  return (
    <DataGrid
      autoHeight
      showToolbar
      disableRowSelectionOnClick
      disableVirtualization // listes courtes et paginées ; rend aussi les cellules lisibles par les lecteurs d'écran
      pageSizeOptions={PAGE_SIZES}
      initialState={{ pagination: { paginationModel: { pageSize: 25 } } }}
      localeText={frFR.components.MuiDataGrid.defaultProps.localeText}
      {...props}
    />
  );
}
