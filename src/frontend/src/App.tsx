/** Coquille : barre du haut et un écran à la fois, sur téléphone comme sur ordinateur. */
import Box from "@mui/material/Box";
import { useRef, useState } from "react";
import { MenuDrawer } from "./components/MenuDrawer";
import { TopBar } from "./components/TopBar";
import { DEMO_MERCHANT } from "./constants/texts";
import { useConversation } from "./hooks/useConversation";
import { useReveal } from "./hooks/useReveal";
import { useSidebar } from "./hooks/useSidebar";
import type { Screen } from "./types/ui";
import { FollowView } from "./views/FollowView";
import { PricingView } from "./views/PricingView";
import { TalkView } from "./views/TalkView";

export function App() {
  const [screen, setScreen] = useState<Screen>("talk");
  const shell = useRef<HTMLDivElement>(null);
  useReveal(shell, { mark: "[data-frame]" });
  const sidebar = useSidebar();
  const conversation = useConversation(DEMO_MERCHANT);
  const [isListening, setListening] = useState(false);
  // « Message vocal » n'est pas un écran : il ouvre l'écoute sous la discussion.
  // Toute autre navigation la ferme, et donc coupe le micro.
  const go = (target: Screen) => {
    setListening(target === "voice");
    setScreen(target === "voice" ? "talk" : target);
  };
  const startOver = () => {
    go("talk");
    void conversation.reset();
  };
  // Conversation et suivi restent montés pour ne pas perdre la discussion.
  const pane = (name: Screen) => ({
    display: screen === name ? "flex" : "none",
    flexDirection: "column",
    flex: 1,
    minHeight: 0,
    px: { xs: 2, md: 4 },
  });

  return (
    <Box sx={{ display: "flex" }}>
    <MenuDrawer sidebar={sidebar} screen={screen} onChange={go} onNewChat={startOver} />
    <Box ref={shell} sx={{ flex: 1, minWidth: 0, height: "100dvh", display: "flex", flexDirection: "column",
      maxWidth: 1040, mx: "auto" }}>
      <TopBar screen={screen} onChange={go} sidebar={sidebar} />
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
