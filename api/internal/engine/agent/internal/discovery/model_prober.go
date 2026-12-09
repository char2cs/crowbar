package discovery

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const (
	parentKey        = "parent"
	valueKey         = "value"
	placeholderOpen  = '{'
	placeholderClose = '}'
	notPlaceholder   = -1
)

type ModelProber struct {
	exec    ModelExecutor
	paths   ModelPaths
	fetcher ManifestFetcher
}

func NewModelProber(
	exec ModelExecutor,
	paths ModelPaths,
	fetcher ManifestFetcher,
) *ModelProber {
	return &ModelProber{exec: exec, paths: paths, fetcher: fetcher}
}

func (p *ModelProber) Probe(
	ctx context.Context,
	d *descriptor.Descriptor,
	opts ModelProbeOptions,
) (
	found []Model,
	err error,
) {
	if !declaresDiscovery(d) {
		return nil, ErrUnsupported
	}
	disc := d.Model.Discover
	cwd, err := validWorkdir(opts.Cwd)
	if err != nil {
		return nil, err
	}
	timeout := time.Duration(disc.EffectiveTimeoutMS()) * time.Millisecond
	probeCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	raw, err := p.fetch(probeCtx, d, cwd, opts)
	if err != nil {
		return nil, err
	}
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, ErrMalformedOutput
	}
	rows := p.paths.Select([]any{doc}, disc.ItemsPath)
	found = p.mapModels(rows, discoverMapping(d))
	if root, ok := doc.(map[string]any); ok {
		p.flagCurrent(found, disc.CurrentID, root)
	}
	return found, nil
}

func declaresDiscovery(d *descriptor.Descriptor) bool {
	return d != nil && d.Model != nil && d.Model.Discover != nil
}

func (p *ModelProber) flagCurrent(
	found []Model,
	template string,
	reply map[string]any,
) {
	id, ok := p.render(template, reply)
	if !ok {
		return
	}
	for i := range found {
		found[i].Default = found[i].ID == id
	}
}

func (p *ModelProber) fetch(
	ctx context.Context,
	d *descriptor.Descriptor,
	cwd string,
	opts ModelProbeOptions,
) (
	raw []byte,
	err error,
) {
	disc := d.Model.Discover
	limit := disc.EffectiveMaxStdoutBytes()
	if disc.API == nil {
		return p.exec.Command(d, cwd, opts, limit).Run(ctx, disc.Command)
	}
	raw, err = p.exec.Call(ctx, d, cwd, opts, disc.API.Call, disc.API.Params)
	if err != nil {
		return nil, fmt.Errorf("discovery: %s: %w", d.ID, err)
	}
	if len(raw) > limit {
		return nil, ErrMalformedOutput
	}
	return raw, nil
}

func validWorkdir(dir string) (
	clean string,
	err error,
) {
	if dir == "" || !filepath.IsAbs(dir) {
		return "", ErrInvalidWorkdir
	}
	clean = filepath.Clean(dir)
	info, err := os.Stat(clean)
	if err != nil || !info.IsDir() {
		return "", ErrInvalidWorkdir
	}
	return clean, nil
}

func discoverMapping(d *descriptor.Descriptor) (mapping modelItemMapping) {
	disc := d.Model.Discover
	mapping = modelItemMapping{
		OrderBy: disc.OrderBy,
		Item: modelItemShape{
			Each:          disc.Item.Each,
			ID:            disc.Item.ID,
			Label:         disc.Item.Label,
			Efforts:       disc.Item.Efforts,
			DefaultEffort: disc.Item.DefaultEffort,
		},
	}
	if m := disc.KeepWhen; m != nil {
		mapping.KeepWhen = &modelFieldMatch{Field: m.Field, Equals: m.Equals}
	}
	if m := disc.DefaultWhen; m != nil {
		mapping.DefaultWhen = &modelFieldMatch{Field: m.Field, Equals: m.Equals}
	}
	return mapping
}

func (p *ModelProber) mapModels(
	rows []any,
	m modelItemMapping,
) (
	out []Model,
) {
	kept := p.keptCandidates(rows, m)
	if m.OrderBy != "" {
		slices.SortStableFunc(kept, compareOrder)
	}
	out = make([]Model, 0, len(kept))
	for _, c := range kept {
		out = append(out, p.renderRows(c.row, m)...)
	}
	return out
}

func (p *ModelProber) renderRows(
	parent map[string]any,
	m modelItemMapping,
) (
	out []Model,
) {
	for _, row := range p.subRows(parent, m.Item.Each) {
		if rendered, ok := p.renderModel(row, m); ok {
			out = append(out, rendered)
		}
	}
	return out
}

func (p *ModelProber) keptCandidates(
	rows []any,
	m modelItemMapping,
) (
	kept []modelCandidate,
) {
	for _, v := range rows {
		row, ok := v.(map[string]any)
		if !ok || !p.fieldMatches(row, m.KeepWhen) {
			continue
		}
		order, _ := numericOf(p.paths.Field(row, m.OrderBy))
		kept = append(kept, modelCandidate{row: row, order: order})
	}
	return kept
}

func compareOrder(
	left modelCandidate,
	right modelCandidate,
) int {
	switch {
	case left.order < right.order:
		return -1
	case left.order > right.order:
		return 1
	default:
		return 0
	}
}

func (p *ModelProber) subRows(
	row map[string]any,
	each string,
) (
	out []map[string]any,
) {
	if each == "" {
		return []map[string]any{row}
	}
	for _, v := range p.paths.Select([]any{row}, each) {
		child, ok := v.(map[string]any)
		if !ok {
			child = map[string]any{valueKey: v}
		}
		out = append(out, mergedRow(child, row))
	}
	return out
}

func mergedRow(
	child map[string]any,
	parent map[string]any,
) (
	merged map[string]any,
) {
	merged = make(map[string]any, len(child)+1)
	maps.Copy(merged, child)
	merged[parentKey] = parent
	return merged
}

func (p *ModelProber) fieldMatches(
	row map[string]any,
	m *modelFieldMatch,
) bool {
	if m == nil {
		return true
	}
	got, gotOK := scalarString(p.paths.Field(row, m.Field))
	want, wantOK := scalarString(m.Equals)
	bothScalar := gotOK && wantOK
	return bothScalar && got == want
}

func (p *ModelProber) renderModel(
	row map[string]any,
	m modelItemMapping,
) (
	Model,
	bool,
) {
	item := m.Item
	id, _ := p.render(item.ID, row)
	label, _ := p.render(item.Label, row)
	if id == "" || label == "" {
		return Model{}, false
	}
	defaultEffort, _ := p.render(item.DefaultEffort, row)
	statedDefault := m.DefaultWhen != nil && p.fieldMatches(row, m.DefaultWhen)
	return Model{
		ID:            id,
		Label:         label,
		DefaultEffort: defaultEffort,
		Efforts:       stringsOf(p.paths.Select([]any{row}, item.Efforts)),
		Default:       statedDefault,
	}, true
}

func (p *ModelProber) render(
	template string,
	row map[string]any,
) (
	out string,
	complete bool,
) {
	complete = template != ""
	var b strings.Builder
	for i := 0; i < len(template); i++ {
		end := placeholderEnd(template, i)
		if end == notPlaceholder {
			b.WriteByte(template[i])
			continue
		}
		v, ok := scalarString(p.paths.Field(row, template[i+1:end]))
		complete = complete && ok && v != ""
		b.WriteString(v)
		i = end
	}
	return b.String(), complete
}

func placeholderEnd(
	template string,
	start int,
) int {
	if template[start] != placeholderOpen {
		return notPlaceholder
	}
	for j := start + 1; j < len(template); j++ {
		if template[j] == placeholderOpen {
			return notPlaceholder
		}
		if template[j] == placeholderClose {
			return closeIndex(j, start)
		}
	}
	return notPlaceholder
}

func closeIndex(
	closeAt int,
	openAt int,
) int {
	if closeAt == openAt+1 {
		return notPlaceholder
	}
	return closeAt
}

func scalarString(v any) (
	string,
	bool,
) {
	switch t := v.(type) {
	case string:
		return t, true
	case bool:
		return strconv.FormatBool(t), true
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64), true
	default:
		return "", false
	}
}

func numericOf(v any) (
	float64,
	bool,
) {
	switch t := v.(type) {
	case float64:
		return t, true
	case string:
		f, err := strconv.ParseFloat(t, 64)
		return f, err == nil
	default:
		return 0, false
	}
}

func stringsOf(vals []any) (
	out []string,
) {
	out = make([]string, 0, len(vals))
	for _, v := range vals {
		if s, ok := scalarString(v); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}
