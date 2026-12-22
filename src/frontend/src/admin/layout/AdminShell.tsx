/** Coquille du back-office : barre latérale claire, barre du haut, contenu sur fond doux (cartes blanches). */
import Box from "@mui/material/Box";
import Drawer from "@mui/material/Drawer";
import { useState, type ReactNode } from "react";
import { AdminTopBar } from "./AdminTopBar";
import { SIDEBAR_WIDTH, SidebarContent } from "./AdminSidebar";

interface Props {
  actor: string;
  onLogout: () => void;
  children: ReactNode;
}

export function AdminShell({ actor, onLogout, children }: Props) {
  const [isMenuOpen, setMenuOpen] = useState(false);
  return (
    <Box sx={{ display: "flex", minHeight: "100dvh", bgcolor: "background.default" }}>
      <Box sx={{ display: { xs: "none", md: "block" }, width: SIDEBAR_WIDTH, flexShrink: 0, borderRight: 1, borderColor: "divider",
        bgcolor: "background.paper", position: "sticky", top: 0, height: "100dvh", overflowY: "auto" }}>
        <SidebarContent />
      </Box>
      <Drawer open={isMenuOpen} onClose={() => setMenuOpen(false)} sx={{ display: { md: "none" } }}
        slotProps={{ paper: { sx: { width: SIDEBAR_WIDTH } } }}>
        <SidebarContent onNavigate={() => setMenuOpen(false)} />
      </Drawer>
      <Box sx={{ flex: 1, minWidth: 0, display: "flex", flexDirection: "column" }}>
        <AdminTopBar actor={actor} onMenu={() => setMenuOpen(true)} onLogout={onLogout} />
        <Box component="main" sx={{ flex: 1, p: { xs: 2, md: 4 } }}>{children}</Box>
      </Box>
    </Box>
  );
}
