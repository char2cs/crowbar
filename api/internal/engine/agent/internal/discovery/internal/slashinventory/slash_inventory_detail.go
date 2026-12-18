package slashinventory

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/capture"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/probecmd"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/discovery/internal/slashrow"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const detailIDPlaceholder = "{id}"

func fanOut(
	ctx context.Context,
	p *descriptor.CatalogPipelineSpec,
	rows []slashrow.SlashInventoryRow,
	maxItems int,
	runner probecmd.ModelRunner,
) (
	results []slashrow.SlashDetailResult,
) {
	results = make([]slashrow.SlashDetailResult, len(rows))
	slots := make(chan struct{}, p.EffectiveDetailConcurrency())
	var wg sync.WaitGroup
	for i := range rows {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = detailWithSlot(ctx, slots, p, rows[i], maxItems, runner)
		}(i)
	}
	wg.Wait()
	return results
}

func detailWithSlot(
	ctx context.Context,
	slots chan struct{},
	p *descriptor.CatalogPipelineSpec,
	r slashrow.SlashInventoryRow,
	maxItems int,
	runner probecmd.ModelRunner,
) (
	result slashrow.SlashDetailResult,
) {
	select {
	case slots <- struct{}{}:
	case <-ctx.Done():
		return slashrow.SlashDetailResult{}
	}
	defer func() { <-slots }()
	return detail(ctx, p, r, maxItems, runner)
}

func detail(
	ctx context.Context,
	p *descriptor.CatalogPipelineSpec,
	r slashrow.SlashInventoryRow,
	maxItems int,
	runner probecmd.ModelRunner,
) (
	result slashrow.SlashDetailResult,
) {
	argv := make([]string, len(p.DetailCommand))
	for i, arg := range p.DetailCommand {
		argv[i] = strings.ReplaceAll(arg, detailIDPlaceholder, r.Id)
	}
	raw, err := runner.Run(ctx, argv)
	if err != nil {
		return failedDetail(r.Source, err)
	}
	pattern, err := regexp.Compile(p.DetailPattern)
	if err != nil {
		return slashrow.SlashDetailResult{Err: fmt.Errorf("catalog: detail_pattern: %w", err)}
	}
	match := pattern.FindSubmatch(raw)
	if match == nil {
		return unmatchedDetail(p, r.Source, raw)
	}
	list := capture.NamedCapturesBytes(pattern, match)[p.DetailItemsGroup]
	return slashrow.SlashDetailResult{Candidates: splitItems(list, p.DetailSeparator, r, maxItems)}
}

func failedDetail(
	source string,
	err error,
) slashrow.SlashDetailResult {
	if fatalProbe(err) {
		return slashrow.SlashDetailResult{Err: err}
	}
	return slashrow.SlashDetailResult{Warning: sourceWarning(source, "could not be inspected")}
}

func unmatchedDetail(
	p *descriptor.CatalogPipelineSpec,
	source string,
	raw []byte,
) slashrow.SlashDetailResult {
	if emptyInventory(p.DetailEmptyPattern, raw) {
		return slashrow.SlashDetailResult{}
	}
	return slashrow.SlashDetailResult{Warning: sourceWarning(source, "returned an unrecognized component inventory")}
}

func fatalProbe(err error) bool {
	fatal := []error{
		capture.ErrProbeOutputLimit,
		capture.ErrProbeCommandUnavailable,
		context.Canceled,
		context.DeadlineExceeded,
	}
	for _, sentinel := range fatal {
		if errors.Is(err, sentinel) {
			return true
		}
	}
	return false
}

func emptyInventory(
	pattern string,
	raw []byte,
) bool {
	if pattern == "" {
		return false
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}
	return re.Match(raw)
}

func sourceWarning(
	source string,
	reason string,
) string {
	if source == "" {
		return "One catalog source " + reason + "."
	}
	return "Catalog source " + source + " " + reason + "."
}
