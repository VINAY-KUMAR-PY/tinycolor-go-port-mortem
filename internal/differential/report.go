package differential

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func (r *runner) writeSummaries() error {
	finished := time.Now()
	r.summary.FinishedUTC = finished.UTC().Format(time.RFC3339Nano)
	r.summary.DurationSeconds = finished.Sub(r.started).Seconds()
	if err := os.MkdirAll(r.options.Results, 0o755); err != nil {
		return fmt.Errorf("create results directory: %w", err)
	}
	names := []string{fmt.Sprintf("seed-%d-summary", r.options.Seed)}
	if r.options.SummaryName != "" {
		names = []string{r.options.SummaryName}
	}
	data, err := json.MarshalIndent(r.summary, "", "  ")
	if err != nil {
		return fmt.Errorf("encode summary: %w", err)
	}
	markdown := r.summaryMarkdown()
	for _, name := range names {
		if strings.ContainsAny(name, `/\\`) || name == "." || name == ".." {
			return fmt.Errorf("invalid summary name %q", name)
		}
		if err := os.WriteFile(filepath.Join(r.options.Results, name+".json"), append(data, '\n'), 0o644); err != nil {
			return fmt.Errorf("write JSON summary: %w", err)
		}
		if err := os.WriteFile(filepath.Join(r.options.Results, name+".md"), []byte(markdown), 0o644); err != nil {
			return fmt.Errorf("write Markdown summary: %w", err)
		}
	}
	return nil
}

func (r *runner) summaryMarkdown() string {
	completed := r.summary.CuratedCompleted + r.summary.GeneratedCompleted
	var builder strings.Builder
	fmt.Fprintf(&builder, "# Differential summary: seed %d\n\n", r.summary.Seed)
	fmt.Fprintf(&builder, "- Result: **%s**\n", summaryResult(r.summary))
	fmt.Fprintf(&builder, "- Mode: `%s`\n", r.summary.Mode)
	fmt.Fprintf(&builder, "- Completed: %d (%d curated, %d generated)\n", completed, r.summary.CuratedCompleted, r.summary.GeneratedCompleted)
	fmt.Fprintf(&builder, "- Intended input classes: %d valid, %d invalid\n", r.summary.ValidClassCompleted, r.summary.InvalidClassDone)
	fmt.Fprintf(&builder, "- Mismatches: %d; timeouts: %d; crashes: %d; malformed responses: %d\n", len(r.summary.Mismatches), r.summary.Timeouts, r.summary.Crashes, r.summary.MalformedResponses)
	fmt.Fprintf(&builder, "- Duration: %.3f seconds\n", r.summary.DurationSeconds)
	fmt.Fprintf(&builder, "- Float tolerance: %.0e absolute/relative\n", r.summary.FloatTolerance)
	fmt.Fprintf(&builder, "- Reference: `%s` at `%s` (`%s`)\n", r.summary.Reference.Repository, r.summary.Reference.Commit, r.summary.Reference.SHA256)
	fmt.Fprintf(&builder, "- Go commit: `%s`\n\n", r.summary.GitCommit)

	builder.WriteString("## Operation counts\n\n")
	keys := make([]string, 0, len(r.summary.OperationCounts))
	for key := range r.summary.OperationCounts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	builder.WriteString("| Operation | Cases |\n|---|---:|\n")
	for _, key := range keys {
		fmt.Fprintf(&builder, "| `%s` | %d |\n", key, r.summary.OperationCounts[key])
	}
	if len(r.summary.FragileRegionCounts) > 0 {
		keys = keys[:0]
		for key := range r.summary.FragileRegionCounts {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		builder.WriteString("\n## Fragile-region counts\n\n")
		builder.WriteString("| Region | Cases |\n|---|---:|\n")
		for _, key := range keys {
			fmt.Fprintf(&builder, "| `%s` | %d |\n", key, r.summary.FragileRegionCounts[key])
		}
	}
	if len(r.summary.Mismatches) > 0 {
		builder.WriteString("\n## Mismatches\n\n")
		builder.WriteString("| Case | Signature | Category | Path | Reproductions |\n|---|---|---|---|---:|\n")
		for _, mismatch := range r.summary.Mismatches {
			fmt.Fprintf(&builder, "| `%s` | `%s` | `%s` | `%s` | %d/3 |\n", mismatch.CaseID, mismatch.Signature, mismatch.Difference.Category, mismatch.Difference.Path, mismatch.Reproductions)
		}
	}
	return builder.String()
}

func summaryResult(summary Summary) string {
	if len(summary.Mismatches) == 0 && summary.Timeouts == 0 && summary.Crashes == 0 && summary.MalformedResponses == 0 && !summary.StoppedEarly {
		return "PASS"
	}
	return "FAIL"
}
