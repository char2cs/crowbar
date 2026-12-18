package main

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/stepkind"
)

const (
	triggerManual    = "manual"
	compactSummary   = "Conversation compacted."
	compactNotice    = "[compacting]"
	defaultCompactMS = 600
)

func (t *turn) compact(
	ctx context.Context,
	step sequence.Step,
	_ Scope,
) error {
	action := actionOf[disrupt.Compact](step)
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
	return t.compact(ctx, sequence.Step{Kind: stepkind.KindCompact, Action: &disrupt.Compact{Trigger: triggerManual}}, Scope{})
}
