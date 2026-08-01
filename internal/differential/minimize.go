package differential

import (
	"context"
	"encoding/json"
)

const minimizationProbeLimit = 250

func (r *runner) minimize(request map[string]any, wantedSignature string) map[string]any {
	current := cloneRequest(request)
	probes := 0
	try := func(candidate map[string]any) bool {
		if probes >= minimizationProbeLimit {
			return false
		}
		probes++
		r.summary.ProbeRequests++
		data, err := json.Marshal(candidate)
		if err != nil {
			return false
		}
		ctx, cancel := context.WithTimeout(context.Background(), r.options.Timeout)
		reference, err := r.reference.roundTrip(ctx, data)
		cancel()
		if err != nil {
			return false
		}
		ctx, cancel = context.WithTimeout(context.Background(), r.options.Timeout)
		target, err := r.target.roundTrip(ctx, data)
		cancel()
		if err != nil {
			return false
		}
		diff, err := compareResponses(reference, target)
		return err == nil && diff != nil && signature(diff) == wantedSignature
	}

	for _, field := range []string{"input", "other", "format", "level", "size"} {
		value, ok := current[field].(string)
		if !ok || value == "" {
			continue
		}
		value, current = minimizeField(current, field, value, try)
		_ = value
	}
	if values, ok := current["colors"].([]any); ok {
		for index := range values {
			value, ok := values[index].(string)
			if !ok || value == "" {
				continue
			}
			current = minimizeColorField(current, index, value, try)
		}
	}
	return current
}

func minimizeField(current map[string]any, field, value string, try func(map[string]any) bool) (string, map[string]any) {
	runes := []rune(value)
	granularity := 2
	for len(runes) > 0 {
		chunk := (len(runes) + granularity - 1) / granularity
		reduced := false
		for start := 0; start < len(runes); start += chunk {
			end := start + chunk
			if end > len(runes) {
				end = len(runes)
			}
			candidateRunes := append(append([]rune{}, runes[:start]...), runes[end:]...)
			candidate := cloneRequest(current)
			candidate[field] = string(candidateRunes)
			if try(candidate) {
				current, runes, reduced = candidate, candidateRunes, true
				if granularity > 2 {
					granularity--
				}
				break
			}
		}
		if !reduced {
			if granularity >= len(runes) {
				break
			}
			granularity *= 2
			if granularity > len(runes) {
				granularity = len(runes)
			}
		}
	}
	return string(runes), current
}

func minimizeColorField(current map[string]any, index int, value string, try func(map[string]any) bool) map[string]any {
	runes := []rune(value)
	granularity := 2
	for len(runes) > 0 {
		chunk := (len(runes) + granularity - 1) / granularity
		reduced := false
		for start := 0; start < len(runes); start += chunk {
			end := start + chunk
			if end > len(runes) {
				end = len(runes)
			}
			candidateRunes := append(append([]rune{}, runes[:start]...), runes[end:]...)
			candidate := cloneRequest(current)
			colors := candidate["colors"].([]any)
			colors[index] = string(candidateRunes)
			if try(candidate) {
				current, runes, reduced = candidate, candidateRunes, true
				if granularity > 2 {
					granularity--
				}
				break
			}
		}
		if !reduced {
			if granularity >= len(runes) {
				break
			}
			granularity *= 2
			if granularity > len(runes) {
				granularity = len(runes)
			}
		}
	}
	return current
}
