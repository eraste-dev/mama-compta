/** Vocaux à vérifier : la file de revue humaine, du plus ancien au plus récent (FR-016, FR-020, FR-021). */
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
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
import { fetchReviews } from "../../services/adminApi";
import { ReviewRowView } from "./ReviewRowView";
import { useReviewActions } from "./useReviewActions";

const COLUMNS = [ADMIN.colWhen, ADMIN.colReason, ADMIN.colHeard, ADMIN.correctedFor, ADMIN.colActions];

export function ReviewsView({ onSessionLost }: { onSessionLost: () => void }) {
  const { data, isError } = useQuery({ queryKey: ["admin", "reviews"], queryFn: fetchReviews, retry: false });
  const actions = useReviewActions(onSessionLost);
  if (isError) onSessionLost();

  return (
    <Box sx={{ display: "flex", flexDirection: "column", gap: 3, maxWidth: 1200 }}>
      <Box>
        <Typography component="h1" variant="h1">{ADMIN.reviewsTitle}</Typography>
        <Typography color="text.secondary" sx={{ mt: 0.5 }}>{ADMIN.reviewsHint}</Typography>
      </Box>
      {isError && <Alert severity="error">{ADMIN.errors.generic}</Alert>}
      {actions.notice && <Alert severity={actions.notice.severity}>{actions.notice.text}</Alert>}
      {!data && !isError && <CircularProgress aria-label={ADMIN.loading} />}
      {data && (
        <TableContainer>
          <Table>
            <TableHead>
              <TableRow>{COLUMNS.map((name) => <TableCell key={name}>{name}</TableCell>)}</TableRow>
            </TableHead>
            <TableBody>
              {data.map((review) => (
                <ReviewRowView key={review.id} review={review} disabled={actions.isBusy}
                  onResolve={(text) => actions.resolve.mutate({ id: review.id, text })}
                  onReject={() => actions.reject.mutate(review.id)} />
              ))}
              {data.length === 0 && (
                <TableRow><TableCell colSpan={COLUMNS.length} align="center">{ADMIN.reviewsEmpty}</TableCell></TableRow>
              )}
            </TableBody>
          </Table>
        </TableContainer>
      )}
    </Box>
  );
}
