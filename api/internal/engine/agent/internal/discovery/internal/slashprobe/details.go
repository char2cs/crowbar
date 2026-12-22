package slashprobe

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashprobe/slashtext"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/probe"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/slashrow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/port/process"
)

const (
	inventoryExceededWarning = "Provider inventory exceeded the safe expansion limit; some sources were omitted."
	malformedRowsWarning     = "Some malformed provider inventory rows were omitted."
)

type details struct {
	paths modelshape.Paths
}

func (a details) Probe(
	ctx context.Context,
	s *descriptor.SlashCatalogSpec,
	runner process.Probe,
) (
	slashrow.Result,
	error,
) {
	p := &s.Pipeline
	rows, warnings, err := a.listRows(ctx, s, runner)
	if err != nil {
		return slashrow.Result{}, err
	}
	if len(rows) == 0 {
		return slashrow.Result{Candidates: []slashrow.Candidate{}, Warnings: warnings}, nil
	}
	maxItems := s.EffectiveMaxItems()
	if len(rows) > maxItems {
		rows = rows[:maxItems]
		warnings = append(warnings, inventoryExceededWarning)
	}
	results := fanOut(ctx, p, rows, maxItems, runner)
	if ctx.Err() != nil {
		return slashrow.Result{}, ctx.Err()
	}
	return collect(results, warnings)
}

func (a details) listRows(
	ctx context.Context,
	s *descriptor.SlashCatalogSpec,
	runner process.Probe,
) (
	[]slashrow.InventoryRow,
	[]string,
	error,
) {
	p := &s.Pipeline
	raw, err := runner.Run(ctx, p.Command)
	if err != nil {
		return nil, nil, err
	}
	var document any
	if err := json.Unmarshal(raw, &document); err != nil {
		return nil, nil, probe.ErrCatalogMalformedOutput
	}
	return a.parseRows(a.paths.Select([]any{document}, p.RowsPath), p)
}

func (a details) parseRows(
	values []any,
	p *descriptor.CatalogPipelineSpec,
) (
	rows []slashrow.InventoryRow,
	warnings []string,
	err error,
) {
	rows = make([]slashrow.InventoryRow, 0, len(values))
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
		rows = append(rows, slashrow.InventoryRow{Id: id, Source: sourceOf(id, p.SourcePattern)})
	}
	if len(values) > 0 && objectRows == 0 {
		return nil, nil, probe.ErrCatalogMalformedOutput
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
	return slashtext.NormalizeSource(probe.NamedCaptures(re, match)["source"])
}

func splitItems(
	list string,
	separator string,
	r slashrow.InventoryRow,
	maxItems int,
) (
	out []slashrow.Candidate,
) {
	names := strings.SplitN(list, separator, maxItems+1)
	out = make([]slashrow.Candidate, 0, len(names))
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		out = append(out, slashrow.Candidate{Name: name, Source: r.Source, ID: r.Id})
	}
	return out
}

func collect(
	results []slashrow.DetailResult,
	warnings []string,
) (
	slashrow.Result,
	error,
) {
	candidates := make([]slashrow.Candidate, 0, len(results))
	for _, result := range results {
		if result.Err != nil {
			return slashrow.Result{}, result.Err
		}
		candidates = append(candidates, result.Candidates...)
		if result.Warning != "" {
			warnings = append(warnings, result.Warning)
		}
	}
	return slashrow.Result{Candidates: candidates, Warnings: warnings}, nil
}
