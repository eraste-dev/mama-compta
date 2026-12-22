/**
 * Tableau commun du back-office (MUI X DataGrid, version gratuite) : tri, pagination, recherche,
 * colonnes masquables et export CSV, en français, posé sur une carte à filet fin.
 * Pourquoi : les trois écrans refaisaient chacun un tableau sans tri ni pagination.
 * Pattern : Adapter (un seul endroit connaît la bibliothèque de tableau).
 */
import { DataGrid, type DataGridProps } from "@mui/x-data-grid";
import { frFR } from "@mui/x-data-grid/locales";

const PAGE_SIZES = [10, 25, 50];

/** Carte douce : filet fin, grands coins, en-têtes discrets. Rien ne dépend d'une couleur fixe. */
const card = {
  bgcolor: "background.paper",
  border: 1,
  borderColor: "divider",
  "--DataGrid-t-color-border-base": "var(--mui-palette-divider)",
  "& .MuiDataGrid-columnHeaders": { bgcolor: "transparent" },
  "& .MuiDataGrid-columnHeader": { bgcolor: "transparent", color: "text.secondary" },
  "& .MuiDataGrid-columnHeaderTitle": { fontWeight: 500 },
  "& .MuiDataGrid-cell": { alignItems: "center", display: "flex" },
  "& .MuiDataGrid-row:hover": { bgcolor: "action.hover" },
  // La grille entoure toute cellule qui contient le focus (même celui d'un champ à l'intérieur) :
  // un seul repère doit rester visible, donc l'anneau de la cellule ne sert que si c'est la cellule elle-même.
  "& .MuiDataGrid-cell:focus, & .MuiDataGrid-cell:focus-within, & .MuiDataGrid-columnHeader:focus, & .MuiDataGrid-columnHeader:focus-within": {
    outline: "none",
  },
  "& .MuiDataGrid-cell:focus-visible, & .MuiDataGrid-columnHeader:focus-visible": {
    outline: "2px solid", outlineColor: "primary.main", outlineOffset: -2,
  },
} as const;

/** Mêmes réglages partout ; chaque écran ne donne que ses lignes et ses colonnes. */
export function AdminGrid({ localeText, ...props }: DataGridProps) {
  return (
    <DataGrid
      autoHeight
      showToolbar
      disableRowSelectionOnClick
      disableVirtualization // listes courtes et paginées ; rend aussi les cellules lisibles par les lecteurs d'écran
      pageSizeOptions={PAGE_SIZES}
      initialState={{ pagination: { paginationModel: { pageSize: 25 } } }}
      sx={card}
      {...props}
      // Le texte propre à l'écran (« aucune ligne ») complète le français, il ne le remplace pas.
      localeText={{ ...frFR.components.MuiDataGrid.defaultProps.localeText, ...localeText }}
    />
  );
}
