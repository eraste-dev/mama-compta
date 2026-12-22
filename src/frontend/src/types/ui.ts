/** Types propres à l'interface. */
export type Screen = "talk" | "follow" | "pricing";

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
  /** Ouvre « Mon compte » (FR-037). */
  onAccount?: () => void;
  /** Liste des conversations du tiroir (FR-039). */
  chats?: { activeId: string; onOpen: (id: string) => void; onBeforeDelete: (id: string) => Promise<void> };
}

/** Un enregistrement en cours. */
export interface Recording {
  setPaused: (isPaused: boolean) => void;
  /** Termine et retourne le son ; l'objet ne sert plus ensuite. */
  finish: () => Promise<Blob>;
}

/** Un écran du back-office dans la navigation. */
export interface NavItem {
  path: string;
  label: string;
  Icon: typeof import("@mui/icons-material/FactCheckOutlined").default;
}

/** Un groupe d'écrans sous un intitulé. */
export interface NavGroup {
  label: string;
  items: NavItem[];
}

/** Ce que fait l'assistant : de lui dépend la pose de l'avatar. */
export type AvatarState = "idle" | "listening" | "thinking" | "speaking" | "happy";

/** Pose cible de l'avatar, en valeurs simples (0 à 1, ou radians pour les angles). */
export interface AvatarPose {
  /** Regard et tête : -1 (gauche/haut) à 1 (droite/bas). */
  lookX: number;
  lookY: number;
  /** Inclinaison de la tête, en radians. */
  tilt: number;
  /** Bouche ouverte, de 0 (fermée) à 1. */
  mouthOpen: number;
  /** Sourire, de 0 (neutre) à 1 (grand). */
  smile: number;
  /** Yeux grands ouverts : 1 normal, plus grand si attentif. */
  eyeWide: number;
  /** Sourcils relevés, de 0 à 1. */
  browLift: number;
  /** Petit saut, en unités de scène. */
  bounce: number;
}

/** Position du doigt ou de la souris, de -1 à 1 par rapport à la fenêtre. */
export interface Pointer {
  x: number;
  y: number;
}

/** Trois nombres : position, taille ou rotation en 3D. */
export type Vec3 = [number, number, number];

/** Sens d'une opération pour la commerçante : de l'argent qui entre, qui sort, ou mis de côté. */
export type EntryDirection = "in" | "out" | "aside";

/** Filtre de la liste des opérations (FR-009). */
export type EntryFilter = "all" | "in" | "out";

/** Catégorie de l'activité de la période : ventes, achats ou dépenses (FR-011, FR-040). */
export interface CategoryShare {
  key: "sales" | "purchases" | "expenses";
  label: string;
  amount: number;
  /** Part du total d'activité, de 0 à 1 (sert à dessiner et à écrire le pourcentage). */
  share: number;
  /** Couleur du thème ; l'icône et le libellé portent le sens, jamais la couleur seule. */
  color: "success" | "warning" | "info";
}
