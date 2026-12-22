package sttbench

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

// Summarize résume les résultats d'un fournisseur. Le WER ne porte que sur les phrases dites ;
// les silences ont leur propre compteur d'inventions. Un échec compte comme « rien entendu ».
func Summarize(provider string, results []Result) Summary {
	summary := Summary{Provider: provider, Clips: len(results)}
	var durations []time.Duration
	var werSum float64
	speech := 0
	for _, r := range results {
		if r.Err != "" {
			summary.Failed++
		} else {
			durations = append(durations, r.Took)
		}
		if r.Clip.Text != "" {
			speech++
			werSum += WordErrorRate(r.Clip.Text, r.Heard)
		}
		countChecks(&summary, r)
	}
	if speech > 0 {
		summary.MeanWER = werSum / float64(speech)
	}
	summary.P90 = percentile90(durations)
	return summary
}

// countChecks compte les montants retrouvés et les inventions sur silence.
func countChecks(summary *Summary, r Result) {
	if r.Clip.Text == "" {
		summary.SilenceClips++
		if r.Heard != "" {
			summary.Invented++
		}
	}
	if r.Clip.Amount > 0 {
		summary.AmountClips++
		if AmountMatches(r.Heard, r.Clip.Amount) {
			summary.AmountRight++
		}
	}
}

// percentile90 retourne le rang le plus proche du 90e centile (NFR-001).
func percentile90(durations []time.Duration) time.Duration {
	if len(durations) == 0 {
		return 0
	}
	sorted := slices.Clone(durations)
	slices.Sort(sorted)
	return sorted[int(math.Ceil(0.9*float64(len(sorted))))-1]
}

// Markdown met les résumés en tableau, prêt à coller dans un document.
func Markdown(summaries []Summary) string {
	var out strings.Builder
	out.WriteString("| Fournisseur | Phrases | Échecs | Montants justes | Mots faux (WER) | " +
		"Inventions sur silence | Délai p90 |\n")
	out.WriteString("|---|---|---|---|---|---|---|\n")
	for _, s := range summaries {
		fmt.Fprintf(&out, "| %s | %d | %d | %s | %.0f %% | %s | %s |\n", s.Provider, s.Clips, s.Failed,
			ratio(s.AmountRight, s.AmountClips), s.MeanWER*100, ratio(s.Invented, s.SilenceClips),
			s.P90.Round(100*time.Millisecond))
	}
	return out.String()
}

func ratio(part, whole int) string {
	if whole == 0 {
		return "–"
	}
	return fmt.Sprintf("%.0f %% (%d/%d)", 100*float64(part)/float64(whole), part, whole)
}
