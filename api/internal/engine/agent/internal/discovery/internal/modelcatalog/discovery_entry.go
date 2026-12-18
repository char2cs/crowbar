package modelcatalog

import (
	"slices"
	"time"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelshape"
)

type discoveryEntry struct {
	models         []string
	efforts        map[string][]string
	defaultModel   string
	defaultEfforts map[string]string
	fingerprint    string
	fetchedAt      time.Time
	refreshing     bool
	resolved       bool
}

func newDiscoveryEntry(
	found []modelshape.Shape,
	fingerprint string,
) discoveryEntry {
	return discoveryEntry{
		models:         idsOf(found),
		efforts:        effortsOf(found),
		defaultModel:   defaultOf(found),
		defaultEfforts: defaultEffortsOf(found),
		fingerprint:    fingerprint,
		fetchedAt:      time.Now(),
		resolved:       true,
	}
}

func defaultOf(found []modelshape.Shape) string {
	for _, m := range found {
		if m.Default {
			return m.ID
		}
	}
	return ""
}

func defaultEffortsOf(found []modelshape.Shape) (
	out map[string]string,
) {
	out = make(map[string]string, len(found))
	for _, m := range found {
		if m.DefaultEffort != "" {
			out[m.ID] = m.DefaultEffort
		}
	}
	return out
}

func idsOf(found []modelshape.Shape) (
	out []string,
) {
	out = make([]string, len(found))
	for i, m := range found {
		out[i] = m.ID
	}
	return out
}

func effortsOf(found []modelshape.Shape) (
	out map[string][]string,
) {
	out = make(map[string][]string, len(found)+1)
	var union []string
	for _, m := range found {
		out[m.ID] = m.Efforts
		union = appendMissing(union, m.Efforts)
	}
	out[""] = union
	return out
}

func appendMissing(
	union []string,
	levels []string,
) []string {
	for _, level := range levels {
		if !slices.Contains(union, level) {
			union = append(union, level)
		}
	}
	return union
}
