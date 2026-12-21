package modellist

import (
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/modelshape"
)

const (
	parentKey        = "parent"
	valueKey         = "value"
	placeholderOpen  = '{'
	placeholderClose = '}'
	notPlaceholder   = -1
)

type rendering struct {
	paths modelshape.Paths
}

func MapModels(
	paths modelshape.Paths,
	rows []any,
	mapping modelshape.ItemMapping,
) []modelshape.Shape {
	return rendering{paths: paths}.mapModels(rows, mapping)
}

func (r rendering) mapModels(
	rows []any,
	m modelshape.ItemMapping,
) (
	out []modelshape.Shape,
) {
	kept := r.keptCandidates(rows, m)
	if m.OrderBy != "" {
		slices.SortStableFunc(kept, compareOrder)
	}
	out = make([]modelshape.Shape, 0, len(kept))
	for _, c := range kept {
		out = append(out, r.renderRows(c.Row, m)...)
	}
	return out
}

func (r rendering) renderRows(
	parent map[string]any,
	m modelshape.ItemMapping,
) (
	out []modelshape.Shape,
) {
	for _, row := range r.subRows(parent, m.Item.Each) {
		if rendered, ok := r.renderModel(row, m); ok {
			out = append(out, rendered)
		}
	}
	return out
}

func (r rendering) keptCandidates(
	rows []any,
	m modelshape.ItemMapping,
) (
	kept []modelshape.Candidate,
) {
	for _, v := range rows {
		row, ok := v.(map[string]any)
		if !ok || !r.fieldMatches(row, m.KeepWhen) {
			continue
		}
		order, _ := numericOf(r.paths.Field(row, m.OrderBy))
		kept = append(kept, modelshape.Candidate{Row: row, Order: order})
	}
	return kept
}

func compareOrder(
	left modelshape.Candidate,
	right modelshape.Candidate,
) int {
	switch {
	case left.Order < right.Order:
		return -1
	case left.Order > right.Order:
		return 1
	default:
		return 0
	}
}

func (r rendering) subRows(
	row map[string]any,
	each string,
) (
	out []map[string]any,
) {
	if each == "" {
		return []map[string]any{row}
	}
	for _, v := range r.paths.Select([]any{row}, each) {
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

func (r rendering) fieldMatches(
	row map[string]any,
	m *modelshape.FieldMatch,
) bool {
	if m == nil {
		return true
	}
	got, gotOK := scalarString(r.paths.Field(row, m.Field))
	want, wantOK := scalarString(m.Equals)
	bothScalar := gotOK && wantOK
	return bothScalar && got == want
}

func (r rendering) renderModel(
	row map[string]any,
	m modelshape.ItemMapping,
) (
	modelshape.Shape,
	bool,
) {
	item := m.Item
	id, _ := r.render(item.ID, row)
	label, _ := r.render(item.Label, row)
	if id == "" || label == "" {
		return modelshape.Shape{}, false
	}
	defaultEffort, _ := r.render(item.DefaultEffort, row)
	statedDefault := m.DefaultWhen != nil && r.fieldMatches(row, m.DefaultWhen)
	return modelshape.Shape{
		ID:            id,
		Label:         label,
		DefaultEffort: defaultEffort,
		Efforts:       stringsOf(r.paths.Select([]any{row}, item.Efforts)),
		Default:       statedDefault,
	}, true
}

func (r rendering) render(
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
		v, ok := scalarString(r.paths.Field(row, template[i+1:end]))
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
