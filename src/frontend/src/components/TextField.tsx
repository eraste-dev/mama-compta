/** Saisie au clavier, en secours du micro. La saisie se vide à l'envoi et revient si l'envoi échoue. */
import ArrowUpwardRounded from "@mui/icons-material/ArrowUpwardRounded";
import Box from "@mui/material/Box";
import IconButton from "@mui/material/IconButton";
import InputBase from "@mui/material/InputBase";
import { useState, type FormEvent } from "react";
import { TEXTS } from "../constants/texts";

interface Props {
  disabled: boolean;
  onSend: (text: string) => Promise<boolean>;
}

const send = {
  width: 44,
  height: 44,
  bgcolor: "text.primary",
  color: "background.default",
  "&:hover": { bgcolor: "text.primary" },
  "&.Mui-disabled": { bgcolor: "background.neutral" },
};

export function TextField({ disabled, onSend }: Props) {
  const [text, setText] = useState("");

  async function submit(event: FormEvent) {
    event.preventDefault();
    if (!text.trim() || disabled) return;
    const sent = text.trim();
    // La saisie se vide tout de suite : le message est déjà dans la discussion.
    setText("");
    // Échec : on rend la phrase, sauf si une autre a déjà été commencée.
    if (!(await onSend(sent))) setText((current) => current || sent);
  }

  return (
    <Box component="form" onSubmit={submit}
      sx={{ flex: 1, minWidth: 0, display: "flex", pl: 2.5, pr: 0.75, py: 0.75, borderRadius: 99,
        bgcolor: "background.paper", boxShadow: "0 4px 14px rgba(34,26,24,.07)" }}>
      <InputBase autoFocus fullWidth value={text} placeholder={TEXTS.input}
        onChange={(event) => setText(event.target.value)}
        inputProps={{ "aria-label": TEXTS.input, maxLength: 500 }} />
      <IconButton type="submit" aria-label={TEXTS.send} disabled={disabled || !text.trim()} sx={send}>
        <ArrowUpwardRounded />
      </IconButton>
    </Box>
  );
}
