/** Barre de recherche des modèles : filtre par nom de modèle ou de fournisseur, en tapant (FR-042). */
import SearchOutlined from "@mui/icons-material/SearchOutlined";
import InputAdornment from "@mui/material/InputAdornment";
import TextField from "@mui/material/TextField";
import { ADMIN } from "../../constants/texts";

export function ModelSearch({ value, onChange }: { value: string; onChange: (next: string) => void }) {
  return (
    <TextField size="small" type="search" value={value} onChange={(event) => onChange(event.target.value)}
      placeholder={ADMIN.ai.searchModels} sx={{ width: { xs: "100%", sm: 320 } }}
      slotProps={{
        htmlInput: { "aria-label": ADMIN.ai.searchModels },
        input: { startAdornment: <InputAdornment position="start"><SearchOutlined fontSize="small" /></InputAdornment> },
      }} />
  );
}
