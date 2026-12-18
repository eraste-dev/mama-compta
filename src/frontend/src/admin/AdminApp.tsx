/** Back-office : connexion, puis fournisseurs, vocaux et journal, un par adresse (FR-028 à FR-031). */
import CircularProgress from "@mui/material/CircularProgress";
import Box from "@mui/material/Box";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Navigate, Route, Routes } from "react-router";
import { ADMIN } from "../constants/texts";
import { fetchSession, logout } from "../services/adminApi";
import { AdminShell } from "./layout/AdminShell";
import { AccountsView } from "./accounts/AccountsView";
import { AuditView } from "./audit/AuditView";
import { LoginView } from "./login/LoginView";
import { ProvidersView } from "./providers/ProvidersView";
import { ReviewsView } from "./reviews/ReviewsView";

export function AdminApp() {
  const queryClient = useQueryClient();
  const session = useQuery({ queryKey: ["admin", "session"], queryFn: fetchSession, retry: false });
  // Efface tout ce qui a été lu : rien d'administratif ne reste à l'écran après la sortie.
  const leave = () => queryClient.clear();
  const signOut = useMutation({ mutationFn: logout, onSettled: leave });

  if (session.isPending) {
    return <Box sx={{ display: "grid", placeItems: "center", height: "100dvh" }}><CircularProgress aria-label={ADMIN.loading} /></Box>;
  }
  if (!session.data) return <LoginView onSignedIn={() => void queryClient.invalidateQueries({ queryKey: ["admin"] })} />;

  return (
    <AdminShell actor={session.data.actor} onLogout={() => signOut.mutate()}>
      <Routes>
        <Route path="/fournisseurs" element={<ProvidersView onSessionLost={leave} />} />
        <Route path="/vocaux" element={<ReviewsView onSessionLost={leave} />} />
        <Route path="/comptes" element={<AccountsView onSessionLost={leave} />} />
        <Route path="/journal" element={<AuditView onSessionLost={leave} />} />
        <Route path="*" element={<Navigate to="/fournisseurs" replace />} />
      </Routes>
    </AdminShell>
  );
}
