/** Fenêtre de recherche centrée : le champ en haut, les résultats dessous. */
import CloseRounded from "@mui/icons-material/CloseRounded";
import Box from "@mui/material/Box";
import Dialog from "@mui/material/Dialog";
import IconButton from "@mui/material/IconButton";
import InputBase from "@mui/material/InputBase";
import { useState } from "react";
import { TEXTS } from "../constants/texts";
import { ScrollArea } from "./ScrollArea";
import { SearchResults } from "./SearchResults";

interface Props {
  isOpen: boolean;
  onClose: () => void;
  onPick: () => void;
}

export function SearchDialog({ isOpen, onClose, onPick }: Props) {
  const [query, setQuery] = useState("");

  return (
    <Dialog open={isOpen} onClose={onClose} fullWidth maxWidth="sm"
      TransitionProps={{ onExited: () => setQuery("") }}
      slotProps={{ paper: { "aria-label": TEXTS.search, sx: { height: "min(70dvh, 440px)", borderRadius: "20px", backgroundImage: "none" } } }}>
      <Box sx={{ display: "flex", alignItems: "center", pl: 3, pr: 1.5, py: 1.5 }}>
        <InputBase autoFocus fullWidth value={query} placeholder={`${TEXTS.search}…`}
          onChange={(event) => setQuery(event.target.value)} inputProps={{ "aria-label": TEXTS.search }} />
        <IconButton aria-label={TEXTS.closeSearch} onClick={onClose}>
          <CloseRounded />
        </IconButton>
      </Box>
      <ScrollArea>
        <SearchResults query={query} onOpen={onPick} />
      </ScrollArea>
    </Dialog>
  );
}
