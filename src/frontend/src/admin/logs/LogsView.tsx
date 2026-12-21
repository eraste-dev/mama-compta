/**
 * Logs : une page, deux onglets. 1) « Journal » : qui a modifié quoi au back-office (FR-031).
 * 2) « Logs » : les appels aux modèles d'IA, sans aucun texte de commerçante (FR-044).
 * Un onglet = une adresse, donc un lien direct et le bouton « retour » fonctionnent.
 */
import Box from "@mui/material/Box";
import Tab from "@mui/material/Tab";
import Tabs from "@mui/material/Tabs";
import { Link, Navigate, Route, Routes, useLocation } from "react-router";
import { ADMIN } from "../../constants/texts";
import { ActivityView } from "../activity/ActivityView";
import { AuditView } from "../audit/AuditView";

const JOURNAL = "/logs/journal";
const CALLS = "/logs/ia";

export function LogsView({ onSessionLost }: { onSessionLost: () => void }) {
  const { pathname } = useLocation();
  const current = pathname.startsWith(CALLS) ? CALLS : JOURNAL;

  return (
    <Box sx={{ display: "flex", flexDirection: "column", gap: 2, maxWidth: 1200 }}>
      <Tabs value={current} aria-label={ADMIN.logsTitle}>
        <Tab component={Link} to={JOURNAL} value={JOURNAL} label={ADMIN.tabJournal} />
        <Tab component={Link} to={CALLS} value={CALLS} label={ADMIN.tabLogs} />
      </Tabs>
      <Routes>
        <Route path="journal" element={<AuditView onSessionLost={onSessionLost} />} />
        <Route path="ia" element={<ActivityView onSessionLost={onSessionLost} />} />
        <Route path="*" element={<Navigate to={JOURNAL} replace />} />
      </Routes>
    </Box>
  );
}
