/** Back-office : connexion, puis fournisseurs et journal (FR-028 à FR-031). */
import CircularProgress from "@mui/material/CircularProgress";
import Box from "@mui/material/Box";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { useState } from "react";
import { ADMIN } from "../constants/texts";
import { fetchSession, logout } from "../services/adminApi";
import type { AdminScreen } from "../types/ui";
import { AdminShell } from "./layout/AdminShell";
import { AuditView } from "./audit/AuditView";
import { LoginView } from "./login/LoginView";
import { ProvidersView } from "./providers/ProvidersView";
import { ReviewsView } from "./reviews/ReviewsView";

export function AdminApp() {
  const queryClient = useQueryClient();
  const [screen, setScreen] = useState<AdminScreen>("providers");
  const session = useQuery({ queryKey: ["admin", "session"], queryFn: fetchSession, retry: false });
  // Efface tout ce qui a été lu : rien d'administratif ne reste à l'écran après la sortie.
  const leave = () => queryClient.clear();
  const signOut = useMutation({ mutationFn: logout, onSettled: leave });

  if (session.isPending) {
    return <Box sx={{ display: "grid", placeItems: "center", height: "100dvh" }}><CircularProgress aria-label={ADMIN.loading} /></Box>;
  }
  if (!session.data) return <LoginView onSignedIn={() => void queryClient.invalidateQueries({ queryKey: ["admin"] })} />;

  return (
    <AdminShell actor={session.data.actor} screen={screen} onChange={setScreen} onLogout={() => signOut.mutate()}>
      {screen === "providers" && <ProvidersView onSessionLost={leave} />}
      {screen === "reviews" && <ReviewsView onSessionLost={leave} />}
      {screen === "audit" && <AuditView onSessionLost={leave} />}
    </AdminShell>
  );
}
