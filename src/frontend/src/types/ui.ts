/** Types propres à l'interface. */
export type Screen = "talk" | "follow" | "voice" | "pricing";

/** Écrans du back-office. */
export type AdminScreen = "providers" | "reviews" | "audit";

export type MicStatus = "pending" | "listening" | "unavailable";

/** Avancement d'un vocal. */
export type VoiceStep = "recording" | "sending" | "nothingHeard" | "failed";

/** Réglages d'une entrée animée : `active` la rejoue quand l'écran redevient visible. */
export interface RevealOptions {
  active?: boolean;
  delay?: number;
  /** Sélecteur des éléments animés ; `data-reveal` par défaut. */
  mark?: string;
}

/** État du tiroir des liens. */
export interface Sidebar {
  isDocked: boolean;
  isOpen: boolean;
  open: () => void;
  close: () => void;
}

/** Ce qu'il faut à la navigation, dépliée ou réduite. */
export interface MenuProps {
  sidebar: Sidebar;
  screen: Screen;
  onChange: (screen: Screen) => void;
  onNewChat: () => void;
}

/** Un enregistrement en cours. */
export interface Recording {
  setPaused: (isPaused: boolean) => void;
  /** Termine et retourne le son ; l'objet ne sert plus ensuite. */
  finish: () => Promise<Blob>;
}
