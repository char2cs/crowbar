package slashtext

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/capture"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/modelshape"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashrow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

type SlashTextSection struct {
	Paths modelshape.ModelPaths
}

func (t SlashTextSection) Probe(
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
	pattern, err := regexp.Compile(p.ItemPattern)
	if err != nil {
		return slashrow.SlashResult{}, fmt.Errorf("catalog: item_pattern: %w", err)
	}
	sections := t.sections(document, p)
	if len(sections) == 0 {
		return slashrow.SlashResult{}, capture.ErrCatalogMalformedOutput
	}
	candidates := matchSections(pattern, sections, s.EffectiveMaxItems()+1)
	return slashrow.SlashResult{Candidates: candidates}, nil
}

func (t SlashTextSection) sections(
	document any,
	p *descriptor.CatalogPipelineSpec,
) (
	sections []string,
) {
	for _, value := range t.Paths.Select([]any{document}, p.TextPath) {
		text, ok := value.(string)
		if !ok {
			continue
		}
		sections = append(sections, capture.LiteralSections(text, p.StartMarker, p.EndMarker)...)
	}
	return sections
}

func matchSections(
	pattern *regexp.Regexp,
	sections []string,
	limit int,
) (
	candidates []slashrow.SlashCandidate,
) {
	candidates = make([]slashrow.SlashCandidate, 0)
	for _, section := range sections {
		remaining := limit - len(candidates)
		if remaining <= 0 {
			break
		}
		candidates = append(candidates, matchSection(pattern, section, remaining)...)
	}
	return candidates
}

func matchSection(
	pattern *regexp.Regexp,
	section string,
	limit int,
) (
	out []slashrow.SlashCandidate,
) {
	out = make([]slashrow.SlashCandidate, 0, limit)
	for _, match := range pattern.FindAllStringSubmatch(section, limit) {
		captures := capture.NamedCaptures(pattern, match)
		name := strings.TrimSpace(captures["name"])
		if name == "" {
			continue
		}
		out = append(out, slashrow.SlashCandidate{
			Name:        name,
			Description: strings.TrimSpace(captures["description"]),
			Source:      strings.TrimSpace(captures["source"]),
		})
	}
	return out
}
