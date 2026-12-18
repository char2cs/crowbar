package slashinventory

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/capture"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashrow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashtext"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	inventoryExceededWarning = "Provider inventory exceeded the safe expansion limit; some sources were omitted."
	malformedRowsWarning     = "Some malformed provider inventory rows were omitted."
)

type slashInventoryDetails struct {
	paths modelshape.ModelPaths
}

func (a slashInventoryDetails) Probe(
	ctx context.Context,
	s *descriptor.SlashCatalogSpec,
	runner probecmd.ModelRunner,
) (
	slashrow.SlashResult,
	error,
) {
	p := &s.Pipeline
	raw, err := runner.Run(ctx, p.Command)
	if err != nil {
		return slashrow.SlashResult{}, err
	}
	var document any
	if err := json.Unmarshal(raw, &document); err != nil {
		return slashrow.SlashResult{}, capture.ErrCatalogMalformedOutput
	}
	rows, warnings, err := a.parseRows(a.paths.Select([]any{document}, p.RowsPath), p)
	if err != nil {
		return slashrow.SlashResult{}, err
	}
	if len(rows) == 0 {
		return slashrow.SlashResult{Candidates: []slashrow.SlashCandidate{}, Warnings: warnings}, nil
	}
	maxItems := s.EffectiveMaxItems()
	if len(rows) > maxItems {
		rows = rows[:maxItems]
		warnings = append(warnings, inventoryExceededWarning)
	}
	results := fanOut(ctx, p, rows, maxItems, runner)
	if ctx.Err() != nil {
		return slashrow.SlashResult{}, ctx.Err()
	}
	candidates := make([]slashrow.SlashCandidate, 0, len(results))
	for _, result := range results {
		if result.Err != nil {
			return slashrow.SlashResult{}, result.Err
		}
		candidates = append(candidates, result.Candidates...)
		if result.Warning != "" {
			warnings = append(warnings, result.Warning)
		}
	}
	return slashrow.SlashResult{Candidates: candidates, Warnings: warnings}, nil
}

func (a slashInventoryDetails) parseRows(
	values []any,
	p *descriptor.CatalogPipelineSpec,
) (
	rows []slashrow.SlashInventoryRow,
	warnings []string,
	err error,
) {
	rows = make([]slashrow.SlashInventoryRow, 0, len(values))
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
		id = slashtext.TruncateBytes(slashtext.StripControls(id), slashtext.MaxIDBytes)
		rows = append(rows, slashrow.SlashInventoryRow{Id: id, Source: sourceOf(id, p.SourcePattern)})
	}
	if len(values) > 0 && objectRows == 0 {
		return nil, nil, capture.ErrCatalogMalformedOutput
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
	if id != slashtext.StripComposerControls(id) {
		return true
	}
	return strings.HasPrefix(id, "-")
}

func sourceOf(
	id string,
	pattern string,
) string {
	if pattern == "" {
		return slashtext.NormalizeSource(id)
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return ""
	}
	match := re.FindStringSubmatch(id)
	if match == nil {
		return ""
	}
	return slashtext.NormalizeSource(capture.NamedCaptures(re, match)["source"])
}

func splitItems(
	list string,
	separator string,
	r slashrow.SlashInventoryRow,
	maxItems int,
) (
	out []slashrow.SlashCandidate,
) {
	names := strings.SplitN(list, separator, maxItems+1)
	out = make([]slashrow.SlashCandidate, 0, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		out = append(out, slashrow.SlashCandidate{Name: name, Source: r.Source, ID: r.Id})
	}
	return out
}
