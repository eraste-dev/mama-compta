/**
 * Pilote de la discussion : écrit comme le ferait une commerçante, lit ce qui s'affiche, lit le journal.
 * Rien n'est contourné : tout passe par l'écran et l'API réels.
 */
import { expect, type Page } from "@playwright/test";
import type { JournalEntry, Turn } from "../types.ts";

const FIELD = { name: "Écrivez la phrase" } as const;
const TIME_AT_END = /\n?\d{2}:\d{2}\s*$/;

export class Chat {
  private constructor(
    readonly page: Page,
    readonly merchantId: string,
  ) {}

  /** Ouvre l'application, passe en saisie au clavier et attend l'identifiant délivré par le serveur. */
  static async open(page: Page): Promise<Chat> {
    await page.goto("/");
    await page.getByRole("button", { name: "Écrire" }).click();
    await page.waitForFunction(() => window.localStorage.getItem("mc.merchantId"));
    const merchantId = await page.evaluate(() => window.localStorage.getItem("mc.merchantId") ?? "");
    return new Chat(page, merchantId);
  }

  /** Écrit une phrase, l'envoie et attend la réponse de l'assistante. */
  async say(text: string): Promise<Turn> {
    const before = await this.assistantCount();
    const started = Date.now();
    const field = this.page.getByRole("textbox", FIELD);
    await field.fill(text);
    await field.press("Enter");
    return this.readReply(text, before, started);
  }

  /** Appuie sur un gros bouton de réponse (Oui, Non, Mille, Francs) et attend la réponse. */
  async press(label: string): Promise<Turn> {
    const before = await this.assistantCount();
    const started = Date.now();
    await this.page.getByRole("button", { name: label, exact: true }).click();
    return this.readReply(`[bouton ${label}]`, before, started);
  }

  /** Les opérations confirmées du journal, lues par l'API. */
  async journal(): Promise<JournalEntry[]> {
    const response = await this.page.request.get(`/api/merchants/${this.merchantId}/journal`);
    expect(response.ok(), "le journal doit répondre").toBeTruthy();
    return ((await response.json()) as { entries: JournalEntry[] }).entries;
  }

  private assistantCount(): Promise<number> {
    return this.page.locator('[data-author="assistant"]').count();
  }

  private async readReply(said: string, before: number, started: number): Promise<Turn> {
    await this.page.waitForFunction(
      (count) => document.querySelectorAll('[data-author="assistant"]').length > count || !!document.querySelector('[role="alert"]'),
      before,
      { timeout: 120_000 },
    );
    const failed = (await this.page.getByRole("alert").count()) > 0 && (await this.assistantCount()) === before;
    await expect(this.page.getByRole("status")).toHaveCount(0);
    const ms = Date.now() - started;
    if (failed) return { said, reply: "", expects: "", ms, failed };
    const raw = await this.page.locator('[data-author="assistant"]').last().innerText();
    return { said, reply: raw.replace(TIME_AT_END, "").trim(), expects: await this.detectExpects(), ms, failed };
  }

  /** Les boutons de réponse n'existent que si l'API attend une réponse précise. */
  private async detectExpects(): Promise<Turn["expects"]> {
    const yes = this.page.getByRole("button", { name: "Oui", exact: true });
    const thousand = this.page.getByRole("button", { name: "Mille", exact: true });
    try {
      await expect(yes.or(thousand)).toBeVisible({ timeout: 1500 });
    } catch {
      return "";
    }
    return (await thousand.isVisible()) ? "scale" : "yes_no";
  }
}
