/** Titre en deux voix : un début droit, une fin en italique. Réservé aux deux grands titres. */
import Box from "@mui/material/Box";
import Typography from "@mui/material/Typography";

interface Props {
  lead: string;
  accent: string;
  /** `ink` : début à l'encre et fin corail, plus lisible sur le fond chaud de l'accueil. */
  tone?: "coral" | "ink";
  /** `left` pour un titre posé dans une carte ; centré par défaut. */
  align?: "left" | "center";
}

// Couleur pleine : un texte en dégradé est décoratif et moins lisible en plein soleil.
const gradient = { color: "primary.dark" };

const serif = { fontFamily: "'Instrument Serif', serif", fontStyle: "italic", fontWeight: 400, fontSize: "1.12em",
  paddingRight: "0.1em" };

export function AccentTitle({ lead, accent, tone = "coral", align }: Props) {
  const isInk = tone === "ink";
  return (
    <Typography component="h2"
      sx={{ ...(align && { textAlign: align }), fontSize: { xs: "2.2rem", md: "3.25rem" }, fontWeight: 600, lineHeight: 1.1, letterSpacing: "-0.03em" }}>
      <Box component="span" data-reveal sx={{ display: "inline-block", ...(isInk ? {} : gradient) }}>{lead}</Box>{" "}
      <Box component="span" data-reveal sx={{ display: "inline-block", ...serif, ...(isInk ? gradient : {}) }}>
        {accent}
      </Box>
    </Typography>
  );
}
