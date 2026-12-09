package discovery

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	inventoryExceededWarning = "Provider inventory exceeded the safe expansion limit; some sources were omitted."
	malformedRowsWarning     = "Some malformed provider inventory rows were omitted."
)

type slashInventoryDetails struct {
	paths ModelPaths
}

func (a slashInventoryDetails) Probe(
	ctx context.Context,
	s *descriptor.SlashCatalogSpec,
	runner ModelRunner,
) (
	slashResult,
	error,
) {
	p := &s.Pipeline
	raw, err := runner.Run(ctx, p.Command)
	if err != nil {
		return slashResult{}, err
	}
	var document any
	if err := json.Unmarshal(raw, &document); err != nil {
		return slashResult{}, ErrCatalogMalformedOutput
	}
	rows, warnings, err := a.parseRows(a.paths.Select([]any{document}, p.RowsPath), p)
	if err != nil {
		return slashResult{}, err
	}
	if len(rows) == 0 {
		return slashResult{Candidates: []slashCandidate{}, Warnings: warnings}, nil
	}
	maxItems := s.EffectiveMaxItems()
	if len(rows) > maxItems {
		rows = rows[:maxItems]
		warnings = append(warnings, inventoryExceededWarning)
	}
	results := fanOut(ctx, p, rows, maxItems, runner)
	if ctx.Err() != nil {
		return slashResult{}, ctx.Err()
	}
	candidates := make([]slashCandidate, 0, len(results))
	for _, result := range results {
		if result.err != nil {
			return slashResult{}, result.err
		}
		candidates = append(candidates, result.candidates...)
		if result.warning != "" {
			warnings = append(warnings, result.warning)
		}
	}
	return slashResult{Candidates: candidates, Warnings: warnings}, nil
}

func (a slashInventoryDetails) parseRows(
	values []any,
	p *descriptor.CatalogPipelineSpec,
) (
	rows []slashInventoryRow,
	warnings []string,
	err error,
) {
	rows = make([]slashInventoryRow, 0, len(values))
	objectRows, invalidRows := 0, 0
	for _, value := range values {
		object, ok := value.(map[string]any)
		if !ok {
			invalidRows++
			continue
		}
		objectRows++
		if enabled, _ := a.paths.Field(object, p.EnabledField).(bool); !enabled {
			continue
		}
		rawID, _ := a.paths.Field(object, p.IDField).(string)
		id := strings.TrimSpace(rawID)
		if invalidInventoryID(id) {
			invalidRows++
			continue
		}
		id = truncateBytes(stripControls(id), maxIDBytes)
		rows = append(rows, slashInventoryRow{id: id, source: sourceOf(id, p.SourcePattern)})
	}
	if len(values) > 0 && objectRows == 0 {
		return nil, nil, ErrCatalogMalformedOutput
	}
	if invalidRows > 0 {
		warnings = append(warnings, malformedRowsWarning)
	}
	return rows, warnings, nil
}

func invalidInventoryID(id string) bool {
	if id == "" {
		return true
	}
	if id != stripComposerControls(id) {
		return true
	}
	return strings.HasPrefix(id, "-")
}

func sourceOf(
	id string,
	pattern string,
) string {
	if pattern == "" {
		return normalizeSource(id)
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return ""
	}
	match := re.FindStringSubmatch(id)
	if match == nil {
		return ""
	}
	return normalizeSource(namedCaptures(re, match)["source"])
}

func splitItems(
	list string,
	separator string,
	r slashInventoryRow,
	maxItems int,
) (
	out []slashCandidate,
) {
	names := strings.SplitN(list, separator, maxItems+1)
	out = make([]slashCandidate, 0, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		out = append(out, slashCandidate{Name: name, Source: r.source, ID: r.id})
	}
	return out
}
