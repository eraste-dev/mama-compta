// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vitest";
import { prepareVoices, speak } from "./speech";

const voice = (lang: string, localService: boolean) => ({ lang, localService, name: lang }) as SpeechSynthesisVoice;

/** Faux navigateur : comme Chrome, la liste des voix est vide tant que « voiceschanged » n'a pas eu lieu. */
function stubBrowser(loaded: SpeechSynthesisVoice[]) {
  let available: SpeechSynthesisVoice[] = [];
  const listeners: Array<() => void> = [];
  const spoken: string[] = [];
  vi.stubGlobal("SpeechSynthesisUtterance", class { constructor(public text: string) {} voice = null; rate = 1; });
  vi.stubGlobal("speechSynthesis", {
    getVoices: () => available,
    addEventListener: (_: string, listener: () => void) => listeners.push(listener),
    cancel: () => {},
    speak: (utterance: { text: string }) => spoken.push(utterance.text),
  });
  return {
    spoken,
    /** Le navigateur finit de charger les voix. */
    load: () => {
      available = loaded;
      listeners.forEach((listener) => listener());
    },
  };
}

afterEach(() => vi.unstubAllGlobals());

describe("speak", () => {
  it("dit la réponse quand une voix française locale est installée (FR-010)", () => {
    const browser = stubBrowser([voice("en-US", true), voice("fr-FR", true)]);
    prepareVoices();
    browser.load();
    expect(speak("Bonjour")).toBe(true);
    expect(browser.spoken).toEqual(["Bonjour"]);
  });

  it("n'échoue pas au premier appel quand le navigateur charge ses voix en différé", () => {
    const browser = stubBrowser([voice("fr-FR", true)]);
    prepareVoices(); // au démarrage de l'application, avant tout vocal
    browser.load(); // plus tard, le navigateur a fini
    expect(speak("C'est noté.")).toBe(true);
  });

  it("retourne false sans voix française locale, pour prévenir par écrit", () => {
    const browser = stubBrowser([voice("en-US", true), voice("fr-FR", false)]);
    prepareVoices();
    browser.load();
    expect(speak("Bonjour")).toBe(false);
    expect(browser.spoken).toEqual([]);
  });

  it("retourne false sans synthèse vocale du tout", () => {
    vi.stubGlobal("speechSynthesis", undefined);
    expect(speak("Bonjour")).toBe(false);
  });
});
