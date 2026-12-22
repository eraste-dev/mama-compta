/**
 * Recherche globale (Ctrl+K) : une fenêtre avec un champ et des résultats groupés, au clavier
 * (flèches, Entrée, Échap) comme à la souris. Choisir un résultat mène à l'écran qui le contient.
 * Pourquoi : retrouver un fournisseur ou un vocal sans parcourir les écrans.
 */
import SearchRounded from "@mui/icons-material/SearchRounded";
import Box from "@mui/material/Box";
import ButtonBase from "@mui/material/ButtonBase";
import Dialog from "@mui/material/Dialog";
import InputBase from "@mui/material/InputBase";
import Typography from "@mui/material/Typography";
import { useEffect, useState, type KeyboardEvent } from "react";
import { useNavigate } from "react-router";
import { ADMIN } from "../../constants/texts";
import { useSearchOptions, type SearchOption } from "./useSearchOptions";

/** Minuscules et sans accents : « marche » trouve « marché ». */
const plain = (text: string) => text.normalize("NFD").replace(/\p{Diacritic}/gu, "").toLowerCase();

/** Un résultat ; le titre du groupe s'affiche au-dessus du premier de chaque groupe. */
function Result({ option, isFirstOfGroup, isActive, onPick, onHover }: {
  option: SearchOption; isFirstOfGroup: boolean; isActive: boolean; onPick: () => void; onHover: () => void;
}) {
  return (
    <li role="presentation">
      {isFirstOfGroup && <Typography variant="caption" color="text.secondary" sx={{ display: "block", px: 2, pt: 1.5, pb: 0.5 }}>
        {option.group}
      </Typography>}
      <ButtonBase role="option" aria-selected={isActive} onClick={onPick} onMouseMove={onHover} ref={(node) => { if (isActive) node?.scrollIntoView?.({ block: "nearest" }); }}
        sx={{ width: 1, px: 2, height: 40, justifyContent: "flex-start", textAlign: "left", fontSize: ".875rem",
          bgcolor: isActive ? "action.selected" : "transparent" }}>
        {option.label}
      </ButtonBase>
    </li>
  );
}

export function CommandSearch() {
  const [isOpen, setOpen] = useState(false);
  const [query, setQuery] = useState("");
  const [active, setActive] = useState(0);
  const navigate = useNavigate();
  const options = useSearchOptions(isOpen);
  const found = options.filter((option) => plain(option.label).includes(plain(query.trim())));

  useEffect(() => {
    const onKey = (event: globalThis.KeyboardEvent) => {
      if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "k") {
        event.preventDefault();
        setOpen((open) => !open);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);

  const pick = (option: SearchOption | undefined) => {
    if (!option) return;
    setOpen(false);
    navigate(option.path);
  };
  const onKeyDown = (event: KeyboardEvent) => {
    const move = { ArrowDown: 1, ArrowUp: -1 }[event.key];
    if (move) {
      event.preventDefault();
      setActive((index) => Math.min(Math.max(index + move, 0), found.length - 1));
    } else if (event.key === "Enter") pick(found[active]);
  };

  return (
    <>
      <ButtonBase aria-label={ADMIN.searchOpen} onClick={() => setOpen(true)}
        sx={{ gap: 1, px: 1.5, height: 40, minWidth: { sm: 220 }, justifyContent: "flex-start",
          border: 1, borderColor: "divider", bgcolor: "background.paper", color: "text.secondary",
          transition: "border-color 150ms", "&:hover": { borderColor: "text.disabled" } }}>
        <SearchRounded fontSize="small" />
        <Typography sx={{ display: { xs: "none", sm: "block" }, fontSize: ".875rem", flex: 1, textAlign: "left" }}>
          {ADMIN.searchOpen}
        </Typography>
        <Box component="kbd" sx={{ display: { xs: "none", md: "block" }, font: "inherit", fontSize: ".75rem", px: 0.75,
          borderRadius: 1, border: 1, borderColor: "divider" }}>Ctrl K</Box>
      </ButtonBase>
      <Dialog open={isOpen} onClose={() => setOpen(false)} fullWidth maxWidth="sm"
        sx={{ "& .MuiDialog-container": { alignItems: "flex-start" } }}
        slotProps={{ paper: { sx: { mt: 12 } }, transition: { onExited: () => { setQuery(""); setActive(0); } } }}>
        <Box sx={{ display: "flex", alignItems: "center", gap: 1.5, px: 2, height: 56, borderBottom: 1, borderColor: "divider" }}>
          <SearchRounded fontSize="small" sx={{ color: "text.secondary" }} />
          <InputBase autoFocus fullWidth value={query} placeholder={ADMIN.searchPlaceholder} onKeyDown={onKeyDown}
            onChange={(event) => { setQuery(event.target.value); setActive(0); }}
            slotProps={{ input: { "aria-label": ADMIN.searchOpen, role: "combobox", "aria-expanded": true } }} />
        </Box>
        <Box component="ul" role="listbox" sx={{ m: 0, p: 0, pb: 1, listStyle: "none", maxHeight: 360, overflowY: "auto" }}>
          {found.length === 0
            ? <Typography color="text.secondary" sx={{ p: 2 }}>{ADMIN.searchNoResult}</Typography>
            : found.map((option, index) => (
              <Result key={`${option.group}/${option.label}/${index}`} option={option}
                isFirstOfGroup={index === 0 || found[index - 1].group !== option.group}
                isActive={index === active} onPick={() => pick(option)} onHover={() => setActive(index)} />
            ))}
        </Box>
      </Dialog>
    </>
  );
}
