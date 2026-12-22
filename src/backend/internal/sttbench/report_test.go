package sttbench

import (
	"math"
	"strings"
	"testing"
	"time"
)

func result(clip Clip, heard string, took time.Duration) Result {
	return Result{Clip: clip, Heard: heard, Took: took}
}

func TestSummarizeComputesQualityAndSpeed(t *testing.T) {
	sale := Clip{ID: "v1", Category: CategorySale, Text: "j'ai vendu du riz à 5000", Amount: 5000}
	silence := Clip{ID: "s1", Category: CategorySilence}
	results := []Result{
		result(sale, "j'ai vendu du riz à 5000", 2*time.Second),
		result(sale, "j'ai vendu du lit à 500", 4*time.Second),
		result(silence, "Bonne soirée.", time.Second),
		result(silence, "", time.Second),
	}

	got := Summarize("local", results)

	if got.Clips != 4 || got.AmountClips != 2 || got.AmountRight != 1 {
		t.Fatalf("comptes faux : %+v", got)
	}
	if got.Invented != 1 || got.SilenceClips != 2 {
		t.Fatalf("inventions sur silence mal comptées : %+v", got)
	}
	if math.Abs(got.MeanWER-1.0/6) > 0.001 { // parole seule : (0 + 2/6) / 2
		t.Fatalf("WER moyen = %v, attendu 0,1667", got.MeanWER)
	}
	if got.P90 != 4*time.Second {
		t.Fatalf("p90 = %v, attendu 4s", got.P90)
	}
}

func TestSummarizeSeparatesSpeechFromSilenceForWER(t *testing.T) {
	sale := Clip{ID: "v1", Category: CategorySale, Text: "un deux"}
	silence := Clip{ID: "s1", Category: CategorySilence}

	got := Summarize("local", []Result{
		result(sale, "un deux", time.Second),
		result(silence, "Merci", time.Second),
	})

	if got.MeanWER != 0 {
		t.Fatalf("le silence ne doit pas compter dans le WER de la parole : %v", got.MeanWER)
	}
}

func TestSummarizeCountsFailures(t *testing.T) {
	sale := Clip{ID: "v1", Category: CategorySale, Text: "un deux"}

	got := Summarize("local", []Result{{Clip: sale, Err: "injoignable"}, result(sale, "un deux", time.Second)})

	if got.Failed != 1 || got.Clips != 2 {
		t.Fatalf("échecs mal comptés : %+v", got)
	}
}

func TestMarkdownListsEachProvider(t *testing.T) {
	table := Markdown([]Summary{{Provider: "local", Clips: 10, AmountClips: 8, AmountRight: 6}})

	for _, want := range []string{"local", "75 %", "| Fournisseur"} {
		if !strings.Contains(table, want) {
			t.Fatalf("%q absent du tableau :\n%s", want, table)
		}
	}
}
