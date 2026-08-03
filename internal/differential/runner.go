package differential

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var startAdapter = startEndpoint

func Run(options Options, output, diagnostics io.Writer) error {
	if err := validateOptions(&options); err != nil {
		return err
	}
	manifest, err := loadManifest(options.Manifest)
	if err != nil {
		return err
	}
	if options.Reference == "" {
		options.Reference = filepath.Join(".cache", "reference", "tinycolor-"+manifest.Commit+".js")
	}
	if err := verifyReference(options.Reference, manifest); err != nil {
		return err
	}
	curated, names, err := loadCorpus(options.Corpus)
	if err != nil {
		return err
	}

	r := &runner{options: options, out: output, diag: diagnostics, started: time.Now()}
	r.summary = Summary{
		SchemaVersion:      1,
		StartedUTC:         r.started.UTC().Format(time.RFC3339Nano),
		Seed:               options.Seed,
		Mode:               options.Mode,
		OperationCounts:    map[string]int{},
		MismatchCategories: map[string]int{},
		MismatchSignatures: map[string]int{},
		Mismatches:         []Mismatch{},
		FloatTolerance:     floatTolerance,
		Reference:          manifest,
		ReferencePath:      filepath.ToSlash(options.Reference),
		TargetPath:         filepath.ToSlash(options.Target),
		GitCommit:          commandOutput("git", "rev-parse", "HEAD"),
		GoVersion:          commandOutput("go", "version"),
		NodeVersion:        commandOutput(options.Node, "--version"),
	}
	if options.Mode == "fragile" {
		r.summary.FragileRegionCounts = map[string]int{}
	}
	if options.Mode == "curated" || options.Mode == "combined" {
		r.summary.CuratedPlanned = len(curated)
	}
	if options.Mode == "generated" || options.Mode == "combined" || options.Mode == "fragile" {
		r.summary.GeneratedPlanned = options.Cases
	}

	referenceAdapter, err := filepath.Abs(filepath.Join("differential", "reference_adapter.cjs"))
	if err != nil {
		return err
	}
	manifestPath, _ := filepath.Abs(options.Manifest)
	referencePath, _ := filepath.Abs(options.Reference)
	targetPath, _ := filepath.Abs(options.Target)
	r.reference, err = startAdapter("reference adapter", options.Node, referenceAdapter, "--reference", referencePath, "--manifest", manifestPath)
	if err != nil {
		return err
	}
	r.target, err = startAdapter("Go adapter", targetPath)
	if err != nil {
		_ = r.reference.kill()
		return err
	}

	var runErr error
	stop := false
	if options.Mode == "curated" || options.Mode == "combined" {
		for _, item := range curated {
			if err := r.runCase(item); err != nil {
				runErr, stop = err, true
				break
			}
			if r.reachedMismatchLimit() {
				r.summary.StoppedEarly, stop = true, true
				runErr = fmt.Errorf("differential mismatch limit reached")
				break
			}
		}
	}
	if !stop && (options.Mode == "generated" || options.Mode == "combined" || options.Mode == "fragile") {
		generator := splitMix64{state: options.Seed}
		for index := 0; index < options.Cases; index++ {
			var item requestCase
			if options.Mode == "fragile" {
				item = nextFragileCase(options.Seed, index)
			} else {
				item = nextGeneratedCase(&generator, options.Seed, index, names)
			}
			if err := r.runCase(item); err != nil {
				runErr, stop = err, true
				break
			}
			if r.reachedMismatchLimit() {
				r.summary.StoppedEarly, stop = true, true
				runErr = fmt.Errorf("differential mismatch limit reached")
				break
			}
		}
	}

	if stop {
		_ = r.reference.kill()
		_ = r.target.kill()
	} else {
		if err := r.reference.close(); err != nil && runErr == nil {
			runErr = err
		}
		if err := r.target.close(); err != nil && runErr == nil {
			runErr = err
		}
	}
	if len(r.summary.Mismatches) > 0 && runErr == nil {
		runErr = fmt.Errorf("differential run found %d mismatch(es)", len(r.summary.Mismatches))
	}
	if err := r.writeSummaries(); err != nil {
		if runErr != nil {
			return fmt.Errorf("%v; write summary: %w", runErr, err)
		}
		return err
	}
	completed := r.summary.CuratedCompleted + r.summary.GeneratedCompleted
	fmt.Fprintf(output, "differential seed=%d mode=%s completed=%d mismatches=%d timeouts=%d crashes=%d\n", options.Seed, options.Mode, completed, len(r.summary.Mismatches), r.summary.Timeouts, r.summary.Crashes)
	return runErr
}

func validateOptions(options *Options) error {
	if options.Cases < 0 {
		return errors.New("cases cannot be negative")
	}
	if options.MaxMismatches < 0 {
		return errors.New("max-mismatches cannot be negative")
	}
	if options.Timeout <= 0 {
		return errors.New("timeout must be positive")
	}
	if options.Mode != "curated" && options.Mode != "generated" && options.Mode != "fragile" && options.Mode != "combined" {
		return fmt.Errorf("mode must be curated, generated, fragile, or combined: %q", options.Mode)
	}
	return nil
}

func loadManifest(filename string) (Manifest, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return Manifest{}, fmt.Errorf("read reference manifest: %w", err)
	}
	var manifest Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return Manifest{}, fmt.Errorf("decode reference manifest: %w", err)
	}
	if manifest.Commit == "" || manifest.SHA256 == "" || manifest.Size <= 0 || manifest.RawURL == "" {
		return Manifest{}, errors.New("reference manifest is incomplete")
	}
	return manifest, nil
}

func verifyReference(filename string, manifest Manifest) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("read pinned reference: %w", err)
	}
	digest := sha256.Sum256(data)
	actual := hex.EncodeToString(digest[:])
	if int64(len(data)) != manifest.Size || actual != manifest.SHA256 {
		return fmt.Errorf("pinned reference verification failed: size=%d sha256=%s", len(data), actual)
	}
	return nil
}

func (r *runner) runCase(item requestCase) error {
	data, err := json.Marshal(item.Request)
	if err != nil {
		return fmt.Errorf("encode %s: %w", item.ID, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), r.options.Timeout)
	referenceResponse, err := r.reference.roundTrip(ctx, data)
	cancel()
	if err != nil {
		return r.processFailure(item, "reference", err)
	}
	ctx, cancel = context.WithTimeout(context.Background(), r.options.Timeout)
	targetResponse, err := r.target.roundTrip(ctx, data)
	cancel()
	if err != nil {
		return r.processFailure(item, "go", err)
	}

	r.markCompleted(item)
	diff, compareErr := compareResponses(referenceResponse, targetResponse)
	if compareErr != nil {
		r.summary.MalformedResponses++
		diff = &difference{Path: "$", Category: "malformed", Reference: string(referenceResponse), Go: string(targetResponse)}
	}
	if diff == nil {
		return nil
	}
	r.summary.MismatchCategories[diff.Category]++
	mismatchSignature := signature(diff)
	r.summary.MismatchSignatures[mismatchSignature]++
	for index := range r.summary.Mismatches {
		if r.summary.Mismatches[index].Signature == mismatchSignature {
			r.summary.Mismatches[index].Occurrences++
			return nil
		}
	}
	mismatch := Mismatch{
		CaseID: item.ID, Source: item.Source, Class: item.Class, Signature: mismatchSignature, Difference: *diff,
		Request: cloneRequest(item.Request), MinimizedRequest: cloneRequest(item.Request),
		Occurrences: 1,
	}
	mismatch.Reproductions = r.reproduce(item.Request, mismatch.Signature)
	if compareErr == nil {
		mismatch.MinimizedRequest = r.minimize(item.Request, mismatch.Signature)
	}
	mismatch.RawEvidence, mismatch.RawEvidenceSize, mismatch.RawEvidenceSHA256 = r.writeRawEvidence(mismatch, referenceResponse, targetResponse, compareErr)
	r.summary.Mismatches = append(r.summary.Mismatches, mismatch)
	if r.options.Verbose {
		fmt.Fprintf(r.diag, "mismatch case=%s signature=%s category=%s path=%s\n", item.ID, mismatch.Signature, diff.Category, diff.Path)
	}
	return nil
}

func (r *runner) markCompleted(item requestCase) {
	if item.Source == "curated" {
		r.summary.CuratedCompleted++
	} else {
		r.summary.GeneratedCompleted++
	}
	if item.Class == "invalid" {
		r.summary.InvalidClassDone++
	} else {
		r.summary.ValidClassCompleted++
	}
	if operation, ok := item.Request["op"].(string); ok {
		r.summary.OperationCounts[operation]++
	}
	if item.Region != "" {
		r.summary.FragileRegionCounts[item.Region]++
	}
	completed := r.summary.CuratedCompleted + r.summary.GeneratedCompleted
	if r.options.Verbose && completed%10000 == 0 {
		fmt.Fprintf(r.diag, "completed %d cases (%d mismatches)\n", completed, len(r.summary.Mismatches))
	}
}

func (r *runner) processFailure(item requestCase, endpointName string, err error) error {
	category := "process"
	if errors.Is(err, errResponseTimeout) {
		category = "timeout"
		r.summary.Timeouts++
	} else {
		r.summary.Crashes++
	}
	diff := difference{Path: "$." + endpointName, Category: category}
	if endpointName == "reference" {
		diff.Reference = err.Error()
	} else {
		diff.Go = err.Error()
	}
	mismatchSignature := signature(&diff)
	r.summary.MismatchCategories[category]++
	r.summary.MismatchSignatures[mismatchSignature]++
	mismatch := Mismatch{
		CaseID: item.ID, Source: item.Source, Class: item.Class, Signature: mismatchSignature, Difference: diff,
		Request: cloneRequest(item.Request), MinimizedRequest: cloneRequest(item.Request), Occurrences: 1,
	}
	mismatch.RawEvidence, mismatch.RawEvidenceSize, mismatch.RawEvidenceSHA256 = r.writeProcessEvidence(mismatch, endpointName, err)
	r.summary.Mismatches = append(r.summary.Mismatches, mismatch)
	r.summary.StoppedEarly = true
	return fmt.Errorf("case %s %s adapter failure: %w", item.ID, endpointName, err)
}

func (r *runner) reproduce(request map[string]any, wantedSignature string) int {
	data, err := json.Marshal(request)
	if err != nil {
		return 0
	}
	matched := 0
	for range 3 {
		r.summary.ProbeRequests++
		ctx, cancel := context.WithTimeout(context.Background(), r.options.Timeout)
		reference, err := r.reference.roundTrip(ctx, data)
		cancel()
		if err != nil {
			break
		}
		ctx, cancel = context.WithTimeout(context.Background(), r.options.Timeout)
		target, err := r.target.roundTrip(ctx, data)
		cancel()
		if err != nil {
			break
		}
		diff, err := compareResponses(reference, target)
		if err == nil && diff != nil && signature(diff) == wantedSignature {
			matched++
		}
	}
	return matched
}

func (r *runner) reachedMismatchLimit() bool {
	return r.options.MaxMismatches > 0 && len(r.summary.Mismatches) >= r.options.MaxMismatches
}

func (r *runner) writeRawEvidence(mismatch Mismatch, reference, target []byte, compareErr error) (string, int64, string) {
	directory := filepath.Join(r.options.Results, "raw")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return "", 0, ""
	}
	filename := filepath.Join(directory, fmt.Sprintf("seed-%d-%s.json", r.options.Seed, mismatch.Signature))
	evidence := map[string]any{"mismatch": mismatch}
	if compareErr != nil {
		evidence["comparisonError"] = compareErr.Error()
		evidence["referenceResponse"] = string(reference)
		evidence["goResponse"] = string(target)
	} else {
		evidence["referenceResponse"] = json.RawMessage(reference)
		evidence["goResponse"] = json.RawMessage(target)
	}
	data, err := json.MarshalIndent(evidence, "", "  ")
	if err != nil {
		return "", 0, ""
	}
	data = append(data, '\n')
	if os.WriteFile(filename, data, 0o644) != nil {
		return "", 0, ""
	}
	digest := sha256.Sum256(data)
	return filepath.ToSlash(filename), int64(len(data)), hex.EncodeToString(digest[:])
}

func (r *runner) writeProcessEvidence(mismatch Mismatch, endpointName string, processErr error) (string, int64, string) {
	directory := filepath.Join(r.options.Results, "raw")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return "", 0, ""
	}
	filename := filepath.Join(directory, fmt.Sprintf("seed-%d-%s.json", r.options.Seed, mismatch.Signature))
	evidence := map[string]any{
		"mismatch": mismatch,
		"endpoint": endpointName,
		"error":    processErr.Error(),
	}
	data, err := json.MarshalIndent(evidence, "", "  ")
	if err != nil {
		return "", 0, ""
	}
	data = append(data, '\n')
	if os.WriteFile(filename, data, 0o644) != nil {
		return "", 0, ""
	}
	digest := sha256.Sum256(data)
	return filepath.ToSlash(filename), int64(len(data)), hex.EncodeToString(digest[:])
}

func commandOutput(name string, arguments ...string) string {
	result, err := exec.Command(name, arguments...).CombinedOutput()
	if err != nil {
		return "unavailable: " + strings.TrimSpace(string(result))
	}
	return strings.TrimSpace(string(result))
}
