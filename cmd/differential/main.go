// Command differential compares the pinned JavaScript TinyColor reference with
// the native Go JSON Lines adapter over deterministic curated/generated cases.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem/internal/differential"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, differential.Run))
}

type coordinator func(differential.Options, io.Writer, io.Writer) error

func run(arguments []string, output, diagnostics io.Writer, coordinate coordinator) int {
	var options differential.Options
	flags := flag.NewFlagSet("differential", flag.ContinueOnError)
	flags.SetOutput(diagnostics)
	flags.Uint64Var(&options.Seed, "seed", 20260801, "deterministic generator seed")
	flags.IntVar(&options.Cases, "cases", 10000, "number of generated or fragile-region cases")
	flags.StringVar(&options.Corpus, "corpus", "differential/corpus/curated.json", "curated corpus configuration")
	flags.StringVar(&options.Results, "results", "differential/results", "summary and evidence directory")
	flags.IntVar(&options.MaxMismatches, "max-mismatches", 1, "stop after this many mismatches (zero means unlimited)")
	flags.DurationVar(&options.Timeout, "timeout", 2*time.Second, "per-adapter response timeout")
	flags.StringVar(&options.Reference, "reference", "", "verified pinned tinycolor.js path")
	flags.StringVar(&options.Target, "target", "bin/tinycolor", "Go JSON Lines adapter executable")
	flags.StringVar(&options.Mode, "mode", "combined", "curated, generated, fragile, or combined")
	flags.BoolVar(&options.Verbose, "verbose", false, "print progress and mismatch details")
	flags.StringVar(&options.Node, "node", "node", "Node.js executable")
	flags.StringVar(&options.Manifest, "manifest", "differential/reference_manifest.json", "pinned reference manifest")
	flags.StringVar(&options.SummaryName, "summary-name", "", "additional summary basename without extension")
	if err := flags.Parse(arguments); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	if err := coordinate(options, output, diagnostics); err != nil {
		fmt.Fprintln(diagnostics, err)
		return 1
	}
	return 0
}
