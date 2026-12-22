/** Vocaux à vérifier : la file de revue humaine, du plus ancien au plus récent (FR-016, FR-020, FR-021). */
import Alert from "@mui/material/Alert";
import Box from "@mui/material/Box";
import CircularProgress from "@mui/material/CircularProgress";
import Typography from "@mui/material/Typography";
import { useQuery } from "@tanstack/react-query";
import { useConfirm } from "material-ui-confirm";
import { useMemo } from "react";
import { ADMIN } from "../../constants/texts";
import { fetchReviews } from "../../services/adminApi";
import type { Review } from "../../types/admin";
import { AdminGrid } from "../shared/AdminGrid";
import { reviewColumns } from "./reviewColumns";
import { useReviewActions } from "./useReviewActions";

export function ReviewsView({ onSessionLost }: { onSessionLost: () => void }) {
  const { data, isError } = useQuery({ queryKey: ["admin", "reviews"], queryFn: fetchReviews, retry: false });
  const actions = useReviewActions(onSessionLost);
  const confirm = useConfirm();
  if (isError) onSessionLost();

  /** Un rejet ne se défait pas : on demande d'abord (FR-021). */
  const reject = async (review: Review) => {
    const { confirmed } = await confirm({
      title: ADMIN.rejectTitle, description: review.text, confirmationText: ADMIN.reject, cancellationText: ADMIN.cancel,
    });
    if (confirmed) actions.reject.mutate(review.id);
  };
  const columns = useMemo(
    () => reviewColumns({ disabled: actions.isBusy, onResolve: (id, text) => actions.resolve.mutate({ id, text }),
      onReject: (review) => void reject(review) }),
    // eslint-disable-next-line react-hooks/exhaustive-deps -- reject/mutate sont stables à l'usage
    [actions.isBusy],
  );

  return (
    <Box sx={{ display: "flex", flexDirection: "column", gap: 3, maxWidth: 1200 }}>
      <Box>
        <Typography component="h1" variant="h1">{ADMIN.reviewsTitle}</Typography>
        <Typography color="text.secondary" sx={{ mt: 0.5 }}>{ADMIN.reviewsHint}</Typography>
      </Box>
      {isError && <Alert severity="error">{ADMIN.errors.generic}</Alert>}
      {!data && !isError && <CircularProgress aria-label={ADMIN.loading} />}
      {data && (
        <AdminGrid rows={data} columns={columns} aria-label={ADMIN.reviewsTitle} rowHeight={64}
          localeText={{ noRowsLabel: ADMIN.reviewsEmpty }} />
      )}
    </Box>
  );
}
