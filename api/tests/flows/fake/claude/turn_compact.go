package main

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

const (
	triggerManual    = "manual"
	compactSummary   = "Conversation compacted."
	compactNotice    = "[compacting]"
	defaultCompactMS = 600
)

func (t *turn) compact(
	ctx context.Context,
	step script.Step,
	_ Scope,
) error {
	action := actionOf[script.Compact](step)
	trigger := action.Trigger
	if trigger == "" {
		trigger = triggerManual
	}
	t.screen().Line(compactNotice)
	t.emit(ctx, eventPreCompact, "", t.wire().PreCompact(trigger))
	if action.Hold {
		return t.hold(ctx)
	}
	t.pause(ctx, orDefault(action.MS, defaultCompactMS))
	t.emit(ctx, eventPostCompact, "", t.wire().PostCompact(trigger, compactSummary))
	return nil
}

func (t *turn) compactManually(
	ctx context.Context,
) error {
	return t.compact(ctx, script.Step{Kind: script.KindCompact, Action: &script.Compact{Trigger: triggerManual}}, Scope{})
}
