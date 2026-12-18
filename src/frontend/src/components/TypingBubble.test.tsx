// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, it } from "vitest";
import { TypingBubble } from "./TypingBubble";

afterEach(cleanup);

describe("TypingBubble", () => {
  it("annonce l'attente de la réponse aux lecteurs d'écran", () => {
    render(<ul><TypingBubble /></ul>);
    expect(screen.getByRole("status", { name: "Maman Compta réfléchit" })).toBeTruthy();
  });
});
