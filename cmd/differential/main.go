// Command differential compares the pinned JavaScript TinyColor reference with
// the native Go JSON Lines adapter over deterministic curated/generated cases.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem/internal/differential"
)

func main() {
	var options differential.Options
	flag.Uint64Var(&options.Seed, "seed", 20260801, "deterministic generator seed")
	flag.IntVar(&options.Cases, "cases", 10000, "number of generated or fragile-region cases")
	flag.StringVar(&options.Corpus, "corpus", "differential/corpus/curated.json", "curated corpus configuration")
	flag.StringVar(&options.Results, "results", "differential/results", "summary and evidence directory")
	flag.IntVar(&options.MaxMismatches, "max-mismatches", 1, "stop after this many mismatches (zero means unlimited)")
	flag.DurationVar(&options.Timeout, "timeout", 2*time.Second, "per-adapter response timeout")
	flag.StringVar(&options.Reference, "reference", "", "verified pinned tinycolor.js path")
	flag.StringVar(&options.Target, "target", "bin/tinycolor", "Go JSON Lines adapter executable")
	flag.StringVar(&options.Mode, "mode", "combined", "curated, generated, fragile, or combined")
	flag.BoolVar(&options.Verbose, "verbose", false, "print progress and mismatch details")
	flag.StringVar(&options.Node, "node", "node", "Node.js executable")
	flag.StringVar(&options.Manifest, "manifest", "differential/reference_manifest.json", "pinned reference manifest")
	flag.StringVar(&options.SummaryName, "summary-name", "", "additional summary basename without extension")
	flag.Parse()

	if err := differential.Run(options, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
