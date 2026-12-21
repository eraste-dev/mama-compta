/** Rapport lisible d'un passage : tableau personnes × parcours, puis chaque écart avec la phrase fautive. */
import { readdirSync, readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";

const root = join("reports", "runs");
const seed = process.argv[2] ?? readdirSync(root).sort().at(-1);
const dir = join(root, seed);
const runs = readdirSync(dir).map((f) => JSON.parse(readFileSync(join(dir, f), "utf8")));
const mark = (r) => (r.findings.some((f) => f.severity === "bug") ? "ÉCHEC" : r.findings.length ? "à noter" : "ok");

const lines = [`# Parcours en texte — graine ${seed}`, "", `${runs.length} parcours. Rejouer : \`E2E_SEED=${seed} bun run test\`.`, ""];
const scenarios = [...new Set(runs.map((r) => r.scenario))];
const personas = [...new Set(runs.map((r) => r.persona))];
lines.push(`| Parcours | ${personas.join(" | ")} |`, `|---|${personas.map(() => "---").join("|")}|`);
for (const s of scenarios) {
  const cells = personas.map((p) => runs.filter((r) => r.scenario === s && r.persona === p).map(mark).join(", ") || "—");
  lines.push(`| ${s} | ${cells.join(" | ")} |`);
}
lines.push("", "## Écarts", "");
for (const r of runs.filter((x) => x.findings.length)) {
  lines.push(`### ${r.persona} · ${r.scenario}`);
  for (const f of r.findings) lines.push(`- **${f.severity}** : ${f.message}`, `  - dit : « ${f.said} »`, `  - réponse : « ${f.reply.replace(/\n/g, " ")} »`);
  lines.push("");
}
writeFileSync(join("reports", `rapport-${seed}.md`), lines.join("\n"));
console.log(`reports/rapport-${seed}.md`);
