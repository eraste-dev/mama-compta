// Commande compbench : mesure ce que l'application comprend d'un jeu de phrases fictives (ADR-007).
// Elle interroge l'API en marche, comme le ferait l'interface, et n'écrit rien au journal.
//
//	compbench -url http://api:8080
package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"mamancompta/internal/compbench"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "compbench :", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("compbench", flag.ContinueOnError)
	corpusPath := flags.String("corpus", "eval/comprehension/corpus.json", "jeu de phrases")
	url := flags.String("url", "http://127.0.0.1:8080", "adresse de l'API")
	if err := flags.Parse(args); err != nil {
		return err
	}
	corpus, err := compbench.LoadCorpus(*corpusPath)
	if err != nil {
		return err
	}
	results := compbench.Run(context.Background(), compbench.NewHTTPSubject(*url), corpus.Phrases)
	_, err = fmt.Fprint(out, compbench.Format(*url, results))
	return err
}
