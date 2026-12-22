/** Coquille : barre du haut et un écran à la fois, sur téléphone comme sur ordinateur. */
import Box from "@mui/material/Box";
import { useRef, useState } from "react";
import { useLocation, useNavigate } from "react-router";
import { MenuDrawer } from "./components/MenuDrawer";
import { TopBar } from "./components/TopBar";
import { useMerchantId } from "./hooks/useMerchantId";
import { useConversation } from "./hooks/useConversation";
import { useReveal } from "./hooks/useReveal";
import { useSidebar } from "./hooks/useSidebar";
import type { Screen } from "./types/ui";
import { FollowView } from "./views/FollowView";
import { PricingView } from "./views/PricingView";
import { TalkView } from "./views/TalkView";

/** Une adresse par écran : « retour » du navigateur et rechargement gardent l'écran. */
const PATHS: Record<Screen, string> = { talk: "/", follow: "/suivi", pricing: "/tarifs" };
const screenAt = (pathname: string): Screen =>
  (Object.keys(PATHS) as Screen[]).find((name) => PATHS[name] === pathname) ?? "talk";

export function App() {
  const navigate = useNavigate();
  const screen = screenAt(useLocation().pathname);
  const shell = useRef<HTMLDivElement>(null);
  useReveal(shell, { mark: "[data-frame]" });
  const sidebar = useSidebar();
  const conversation = useConversation(useMerchantId());
  const [isListening, setListening] = useState(false);
  // L'écoute s'ouvre sous la discussion (bouton micro) ; toute navigation la ferme, et donc coupe le micro.
  const go = (target: Screen) => {
    setListening(false);
    navigate(PATHS[target]);
  };
  const startOver = () => {
    go("talk");
    void conversation.reset();
  };
  // Reprendre une conversation rangée : on revient à la discussion, ses échanges reviennent à l'écran (FR-039).
  const openChat = (id: string) => {
    go("talk");
    void conversation.open(id).catch((error) => console.error(error));
  };
  // Supprimer la conversation affichée : on la referme d'abord (une question en attente reçoit « non »,
  // FR-007), sinon ce dernier échange la ferait renaître sous le même identifiant.
  const beforeDeleteChat = async (id: string) => {
    if (id === conversation.chatId) await conversation.reset();
  };
  // Conversation et suivi restent montés pour ne pas perdre la discussion.
  const pane = (name: Screen) => ({
    display: screen === name ? "flex" : "none",
    flexDirection: "column",
    flex: 1,
    minHeight: 0,
    // La discussion occupe toute la largeur (barre de défilement au bord) ; les autres écrans restent étroits.
    ...(name === "talk" ? {} : { px: { xs: 2, md: 4 }, maxWidth: 1040, width: 1, mx: "auto" }),
  });

  return (
    <Box sx={{ display: "flex" }}>
    <MenuDrawer sidebar={sidebar} screen={screen} onChange={go} onNewChat={startOver}
      chats={{ activeId: conversation.chatId, onOpen: openChat, onBeforeDelete: beforeDeleteChat }} />
    <Box ref={shell} sx={{ flex: 1, minWidth: 0, height: "100dvh", display: "flex", flexDirection: "column",
      width: 1 }}>
      <TopBar screen={screen} onChange={go} sidebar={sidebar} onNewChat={startOver} canReset={conversation.lines.length > 0} />
      <Box component="main" sx={{ flex: 1, minHeight: 0, display: "flex", flexDirection: "column" }}>
        <Box sx={pane("talk")}>
          <TalkView conversation={conversation} active={screen === "talk"} isListening={isListening} onListen={setListening} />
        </Box>
        <Box sx={pane("follow")}>
          <FollowView active={screen === "follow"} />
        </Box>
        {screen === "pricing" && (
          <Box sx={pane("pricing")}>
            <PricingView />
          </Box>
        )}
      </Box>
    </Box>
    </Box>
  );
}
