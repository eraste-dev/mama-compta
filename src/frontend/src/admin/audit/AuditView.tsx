/** Journal des modifications : qui, quoi, quand (FR-031). Lecture seule. */
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import Chip from "@mui/material/Chip";
import CircularProgress from "@mui/material/CircularProgress";
import Table from "@mui/material/Table";
import TableBody from "@mui/material/TableBody";
import TableCell from "@mui/material/TableCell";
import TableContainer from "@mui/material/TableContainer";
import TableHead from "@mui/material/TableHead";
import TableRow from "@mui/material/TableRow";
import Typography from "@mui/material/Typography";
import { useQuery } from "@tanstack/react-query";
import { ADMIN } from "../../constants/texts";
import { fetchEvents } from "../../services/adminApi";
import type { AuditEvent } from "../../types/admin";

const COLOR = { ok: "success", failed: "error", refused: "warning" } as const;

/** « Activation : local → online » ou « Test : local ». */
const describe = (event: AuditEvent): string => {
  const target = event.from && event.to && event.from !== event.to ? `${event.from} → ${event.to}` : (event.to ?? "");
  return [ADMIN.actions[event.action], event.role?.toUpperCase(), target].filter(Boolean).join(" · ");
};

export function AuditView({ onSessionLost }: { onSessionLost: () => void }) {
  const { data, isError } = useQuery({ queryKey: ["admin", "events"], queryFn: fetchEvents, retry: false });
  if (isError) onSessionLost();

  return (
    <Box sx={{ display: "flex", flexDirection: "column", gap: 3, maxWidth: 1200 }}>
      <Box>
        <Typography component="h1" variant="h1">{ADMIN.auditTitle}</Typography>
        <Typography color="text.secondary" sx={{ mt: 0.5 }}>{ADMIN.auditHint}</Typography>
      </Box>
      {isError && <Alert severity="error">{ADMIN.errors.generic}</Alert>}
      {!data && !isError && <CircularProgress aria-label={ADMIN.loading} />}
      {data && (
        <TableContainer>
          <Table>
            <TableHead>
              <TableRow>
                {[ADMIN.colWhen, ADMIN.colWho, ADMIN.colWhat, ADMIN.colResult].map((name) => <TableCell key={name}>{name}</TableCell>)}
              </TableRow>
            </TableHead>
            <TableBody>
              {data.map((event, index) => (
                <TableRow key={`${event.at}-${index}`} hover>
                  <TableCell sx={{ whiteSpace: "nowrap" }}>{new Date(event.at).toLocaleString("fr-FR")}</TableCell>
                  <TableCell>{event.actor}</TableCell>
                  <TableCell>{describe(event)}</TableCell>
                  <TableCell>
                    <Chip size="small" variant="outlined" color={COLOR[event.result]} label={ADMIN.results[event.result]} />
                  </TableCell>
                </TableRow>
              ))}
              {data.length === 0 && (
                <TableRow><TableCell colSpan={4} align="center">{ADMIN.auditEmpty}</TableCell></TableRow>
              )}
            </TableBody>
          </Table>
        </TableContainer>
      )}
    </Box>
  );
}
