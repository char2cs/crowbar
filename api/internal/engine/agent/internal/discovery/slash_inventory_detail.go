package discovery

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const detailIDPlaceholder = "{id}"

func fanOut(
	ctx context.Context,
	p *descriptor.CatalogPipelineSpec,
	rows []slashInventoryRow,
	maxItems int,
	runner ModelRunner,
) (
	results []slashDetailResult,
) {
	results = make([]slashDetailResult, len(rows))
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
	r slashInventoryRow,
	maxItems int,
	runner ModelRunner,
) (
	result slashDetailResult,
) {
	select {
	case slots <- struct{}{}:
	case <-ctx.Done():
		return slashDetailResult{}
	}
	defer func() { <-slots }()
	return detail(ctx, p, r, maxItems, runner)
}

func detail(
	ctx context.Context,
	p *descriptor.CatalogPipelineSpec,
	r slashInventoryRow,
	maxItems int,
	runner ModelRunner,
) (
	result slashDetailResult,
) {
	argv := make([]string, len(p.DetailCommand))
	for i, arg := range p.DetailCommand {
		argv[i] = strings.ReplaceAll(arg, detailIDPlaceholder, r.id)
	}
	raw, err := runner.Run(ctx, argv)
	if err != nil {
		return failedDetail(r.source, err)
	}
	pattern, err := regexp.Compile(p.DetailPattern)
	if err != nil {
		return slashDetailResult{err: fmt.Errorf("catalog: detail_pattern: %w", err)}
	}
	match := pattern.FindSubmatch(raw)
	if match == nil {
		return unmatchedDetail(p, r.source, raw)
	}
	list := namedCapturesBytes(pattern, match)[p.DetailItemsGroup]
	return slashDetailResult{candidates: splitItems(list, p.DetailSeparator, r, maxItems)}
}

func failedDetail(
	source string,
	err error,
) slashDetailResult {
	if fatalProbe(err) {
		return slashDetailResult{err: err}
	}
	return slashDetailResult{warning: sourceWarning(source, "could not be inspected")}
}

func unmatchedDetail(
	p *descriptor.CatalogPipelineSpec,
	source string,
	raw []byte,
) slashDetailResult {
	if emptyInventory(p.DetailEmptyPattern, raw) {
		return slashDetailResult{}
	}
	return slashDetailResult{warning: sourceWarning(source, "returned an unrecognized component inventory")}
}

func fatalProbe(err error) bool {
	fatal := []error{
		ErrProbeOutputLimit,
		ErrProbeCommandUnavailable,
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
