/** Affiche un message avec son gras (voir services/richText), sans jamais lire de HTML. */
import Box from "@mui/material/Box";
import { parseRich } from "../services/richText";

export function RichText({ text }: { text: string }) {
  return (
    <>
      {parseRich(text).map((part, index) =>
        part.bold ? (
          <Box component="strong" key={index} sx={{ fontWeight: 700 }}>
            {part.text}
          </Box>
        ) : (
          part.text
        ),
      )}
    </>
  );
}
