import { describe, expect, it } from "vitest";
import { formatDuration } from "./activityFormat";

describe("formatDuration", () => {
  it("garde les millisecondes sous une seconde", () => expect(formatDuration(850)).toBe("850 ms"));
  it("passe en secondes avec une virgule", () => expect(formatDuration(4300)).toBe("4,3 s"));
  it("écrit un tiret sans mesure", () => expect(formatDuration(0)).toBe("—"));
});
