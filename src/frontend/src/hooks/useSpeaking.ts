/** Vrai tant que la voix de l'assistant sort des haut-parleurs (FR-010). */
import { useSyncExternalStore } from "react";
import { getSpeaking, subscribeSpeaking } from "../services/speech";

export const useSpeaking = (): boolean => useSyncExternalStore(subscribeSpeaking, getSpeaking);
