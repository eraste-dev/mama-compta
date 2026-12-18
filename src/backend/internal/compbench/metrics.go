package compbench

import (
	"math"
	"slices"
	"time"
)

// Summarize calcule les mesures du jeu (ADR-007). Les phrases en échec technique sont comptées à part.
func Summarize(results []Result) Summary {
	s := Summary{Total: len(results)}
	var delays []time.Duration
	for _, r := range results {
		if r.Err != "" {
			continue
		}
		s.Measured++
		delays = append(delays, r.Observed.Elapsed)
		count(&s, r)
	}
	s.P90 = percentile90(delays)
	return s
}

// count ajoute une phrase mesurée aux ratios dont elle fait partie.
func count(s *Summary, r Result) {
	want := r.Phrase.Expect
	add(&s.Intent, r.IntentOK)
	if r.Understood() {
		s.Understood++
	}
	if want.Amount > 0 {
		add(&s.Amount, r.AmountOK)
	}
	if !operations[want.Intent] {
		add(&s.WrongWrite, r.WrongWrite)
	}
	if clear(want.Intent) {
		add(&s.Repeated, r.Repeated)
	}
}

func add(ratio *Ratio, hit bool) {
	ratio.D++
	if hit {
		ratio.N++
	}
}

// percentile90 retourne le 90e centile (rang le plus proche) ; 0 sans mesure.
func percentile90(delays []time.Duration) time.Duration {
	if len(delays) == 0 {
		return 0
	}
	sorted := slices.Clone(delays)
	slices.Sort(sorted)
	return sorted[int(math.Ceil(0.9*float64(len(sorted))))-1]
}
