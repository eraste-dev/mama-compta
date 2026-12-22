// Commande sttbench : compare des fournisseurs de transcription sur un même jeu de phrases
// fictives enregistrées (NFR-003, NFR-001). Les audios restent dans un dossier hors dépôt.
//
//	sttbench -provider local=http://stt:8080/v1,small
//	sttbench -provider autre=https://…,modèle,VARIABLE_CLÉ -allow-external
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"mamancompta/internal/speech"
	"mamancompta/internal/sttbench"
)

type specs []string

func (s *specs) String() string     { return strings.Join(*s, " ") }
func (s *specs) Set(v string) error { *s = append(*s, v); return nil }

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "sttbench :", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("sttbench", flag.ContinueOnError)
	corpusPath := flags.String("corpus", "eval/stt/corpus.json", "jeu de phrases")
	audioDir := flags.String("audio", "eval/stt/audio", "dossier des enregistrements (hors dépôt)")
	external := flags.Bool("allow-external", false, "accepte qu'un fournisseur en ligne reçoive les voix")
	detail := flags.Bool("detail", false, "liste les phrases ratées")
	var provided specs
	flags.Var(&provided, "provider", "nom=adresse,modèle[,VARIABLE_CLÉ] (répétable)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	providers, err := buildProviders(provided, *external)
	if err != nil {
		return err
	}
	corpus, err := sttbench.LoadCorpus(*corpusPath)
	if err != nil {
		return err
	}
	clips := sttbench.Recorded(corpus.Clips, *audioDir)
	if len(clips) == 0 {
		return fmt.Errorf("aucun enregistrement dans %s", *audioDir)
	}
	var report strings.Builder
	fmt.Fprintf(&report, "%d phrases enregistrées sur %d\n\n", len(clips), len(corpus.Clips))
	var summaries []sttbench.Summary
	for _, provider := range providers {
		results := sttbench.Run(context.Background(), provider, clips, *audioDir)
		summaries = append(summaries, sttbench.Summarize(provider.Name, results))
		if *detail {
			report.WriteString(misses(provider.Name, results))
		}
	}
	report.WriteString(sttbench.Markdown(summaries))
	_, err = io.WriteString(out, report.String())
	return err
}

func buildProviders(provided specs, allowExternal bool) ([]sttbench.Provider, error) {
	if len(provided) == 0 {
		return nil, fmt.Errorf("au moins un -provider est nécessaire")
	}
	var providers []sttbench.Provider
	for _, spec := range provided {
		name, settings, external, err := parseProvider(spec, os.Getenv)
		if err != nil {
			return nil, err
		}
		if external && !allowExternal {
			return nil, fmt.Errorf("%q envoie les voix hors de la machine : "+
				"ajoutez -allow-external après accord (NFR-007)", name)
		}
		providers = append(providers,
			sttbench.Provider{Name: name, Transcriber: speech.NewOpenAICompatible(settings)})
	}
	return providers, nil
}

// misses liste les phrases ratées : échec, montant faux ou invention sur un silence.
func misses(name string, results []sttbench.Result) string {
	var list strings.Builder
	fmt.Fprintf(&list, "## %s : phrases ratées\n", name)
	for _, r := range results {
		wrongAmount := r.Clip.Amount > 0 && !sttbench.AmountMatches(r.Heard, r.Clip.Amount)
		invented := r.Clip.Text == "" && r.Heard != ""
		if r.Err != "" || wrongAmount || invented {
			fmt.Fprintf(&list, "- %s : attendu %q, entendu %q %s\n", r.Clip.ID, r.Clip.Text, r.Heard, r.Err)
		}
	}
	return list.String() + "\n"
}
