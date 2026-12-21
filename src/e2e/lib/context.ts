/**
 * Contexte d'un parcours : la personne, le hasard, la discussion, et le carnet de constats.
 * `check` note chaque écart avec la phrase qui l'a causé ; seuls les « bug » font échouer le test.
 */
import { expect } from "@playwright/test";
import { phrase, type Slots } from "../personas/index.ts";
import type { Finding, Intent, Persona, RunRecord, Severity, TalkIntent, Turn } from "../types.ts";
import type { Chat } from "./chat.ts";
import type { Rng } from "./random.ts";

/** Une réponse qui prétend ne pas pouvoir voir les comptes : c'est le défaut qu'on veut débusquer. */
const CLAIMS_INABILITY = /ne peux pas (vérifier|accéder|voir|consulter)|pas (d')?accès à (vos|votre)|je n'ai pas accès/i;
/** Les propos sans demande d'action : aucun ne doit rien écrire au journal. */
export const TALK_INTENTS: readonly TalkIntent[] = ["greeting", "aboutApp", "privacy", "emotion", "hesitation", "offTopic", "thanks", "askLast"];
/** Ceux où « je n'ai pas bien compris » est un vrai manque : la personne pose une question que l'application devrait savoir traiter. */
const SHOULD_ANSWER: readonly TalkIntent[] = ["aboutApp", "privacy", "askLast", "hesitation"];
const NOT_UNDERSTOOD = /pas bien compris/i;

/**
 * Propos où « je ne vois pas vos chiffres » est une réponse honnête (conseil, bavardage, question sur l'outil).
 * Pour tout le reste (opérations, résultat, rapport, « c'est noté ? », dernière opération), c'est un défaut.
 */
const MAY_SAY_CANNOT_SEE: readonly Intent[] = ["smallTalk", "offTopic", "emotion", "aboutApp", "privacy", "hesitation", "greeting", "thanks"];

/** Au-delà, la commerçante croit que ça ne marche plus. */
const SLOW_MS = 30_000;

export class Context {
  readonly turns: Turn[] = [];
  readonly findings: Finding[] = [];

  constructor(
    readonly chat: Chat,
    readonly persona: Persona,
    readonly rng: Rng,
  ) {}

  /** Écrit une phrase de l'intention donnée et applique les contrôles valables pour tout échange. */
  async say(intent: Intent, slots: Slots = {}): Promise<Turn> {
    return this.record(await this.chat.say(phrase(this.rng, this.persona, intent, slots)), intent);
  }

  /** Dit un propos sans action (saluer, s'informer, hésiter…) : le journal ne doit pas bouger. */
  async talk(intent: TalkIntent = this.rng.pick(TALK_INTENTS)): Promise<Turn> {
    const before = (await this.chat.journal()).length;
    const turn = await this.say(intent);
    this.check((await this.chat.journal()).length === before, `un propos sans demande (${intent}) a écrit au journal`, "bug", turn);
    if (SHOULD_ANSWER.includes(intent) && NOT_UNDERSTOOD.test(turn.reply)) {
      this.check(false, `ne sait pas répondre à une question simple (${intent})`, "warn", turn);
    }
    return turn;
  }

  /** Avec la probabilité donnée, glisse un propos sans action : les gens ne vont pas droit au but. */
  async noise(probability = 0.3): Promise<void> {
    if (this.rng.chance(probability)) await this.talk();
  }

  /** Écrit un texte précis (réponse à une question de l'assistante), sans le tirer d'une banque de phrases. */
  async sayExactly(text: string): Promise<Turn> {
    return this.record(await this.chat.say(text), "confirm");
  }

  /** Appuie sur un bouton de réponse. */
  async press(label: string): Promise<Turn> {
    return this.record(await this.chat.press(label), "confirm");
  }

  /** Répond « oui » ou « non » : tantôt en écrivant, tantôt avec le gros bouton, comme le feraient les gens. */
  async answer(yes: boolean): Promise<Turn> {
    if (this.rng.chance(0.5)) return this.press(yes ? "Oui" : "Non");
    return this.say(yes ? "confirm" : "refuse");
  }

  /** Note un constat ; un « bug » fait aussi échouer le test à sa fin (les autres contrôles continuent). */
  check(ok: boolean, message: string, severity: Severity = "bug", turn?: Turn): void {
    if (ok) return;
    const last = turn ?? this.turns[this.turns.length - 1];
    this.findings.push({ severity, message, said: last?.said ?? "", reply: last?.reply ?? "" });
    if (severity === "bug") expect.soft(ok, message).toBe(true);
  }

  /** La trace du parcours, pour le rapport. */
  async toRecord(seed: number, scenario: string, round: number): Promise<RunRecord> {
    return { seed, persona: this.persona.id, scenario, round, turns: this.turns, findings: this.findings, journal: await this.chat.journal() };
  }

  private record(turn: Turn, intent: Intent): Turn {
    this.turns.push(turn);
    this.check(!turn.failed, "l'écran a montré une erreur au lieu d'une réponse", "bug", turn);
    if (turn.failed) return turn;
    this.check(turn.reply.length > 0, "réponse vide", "bug", turn);
    this.check(turn.ms < SLOW_MS, `réponse lente (${Math.round(turn.ms / 1000)} s)`, "warn", turn);
    if (!MAY_SAY_CANNOT_SEE.includes(intent)) {
      this.check(!CLAIMS_INABILITY.test(turn.reply), "dit ne pas pouvoir voir les comptes alors qu'elle devrait noter ou répondre", "bug", turn);
    }
    return turn;
  }
}
