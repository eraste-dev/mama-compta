/** Gros boutons de réponse, affichés seulement quand l'API attend cette réponse. */
import CheckRounded from "@mui/icons-material/CheckRounded";
import CloseRounded from "@mui/icons-material/CloseRounded";
import Box from "@mui/material/Box";
import Button from "@mui/material/Button";
import { useRef } from "react";
import { ANSWERS, TEXTS } from "../constants/texts";
import { useReveal } from "../hooks/useReveal";
import type { Expects } from "../types/api";

const pill = { borderRadius: 99, minHeight: 60, fontSize: "1.125rem" };
const quiet = { ...pill, bgcolor: "background.paper" };

interface Props {
  expects: Expects;
  disabled: boolean;
  onAnswer: (text: string) => void;
}

export function Answers({ expects, disabled, onAnswer }: Props) {
  const row = useRef<HTMLDivElement>(null);
  useReveal(row, { delay: 0.55 });
  if (!expects) return null;
  const common = { fullWidth: true, disabled, sx: pill };

  return (
    <Box ref={row} sx={{ display: "flex", gap: 1.5 }}>
      <Box data-reveal sx={{ display: "flex", gap: 1.5, width: 1 }}>
      {expects === "yes_no" ? (
        <>
          <Button {...common} variant="contained" color="success" startIcon={<CheckRounded />}
            onClick={() => onAnswer(ANSWERS.yes)}>
            {TEXTS.yes}
          </Button>
          <Button {...common} sx={quiet} color="inherit" startIcon={<CloseRounded color="error" />}
            onClick={() => onAnswer(ANSWERS.no)}>
            {TEXTS.no}
          </Button>
        </>
      ) : (
        [
          { name: TEXTS.thousand, word: ANSWERS.thousand },
          { name: TEXTS.francs, word: ANSWERS.francs },
          // Sans cette issue, la question piégeait l'utilisatrice jusqu'à son expiration.
          { name: TEXTS.no, word: ANSWERS.no },
        ].map(({ name, word }) => (
          <Button {...common} sx={quiet} key={name} color="inherit" onClick={() => onAnswer(word)}>
            {name}
          </Button>
        ))
      )}
      </Box>
    </Box>
  );
}
