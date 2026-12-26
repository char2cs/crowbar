package chatledger

import (
	"context"
	"strings"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatimport"
	storesqlite "github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	"github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/core/migrate/tally"
)

func Plan(
	ctx context.Context,
	env step.Env,
) (
	plan change.Plan,
	err error,
) {
	stamp, err := chatdb.LegacyStamp(env.Home, chatimport.ConverterVersion)
	if err != nil || stamp == "" {
		return change.Plan{}, err
	}
	note, ok := env.Notes[chatimport.StampKey]
	seen := ok && note.Detail == stamp && note.Counts[chatimport.RetryingChats] == 0
	if seen {
		return change.Plan{}, nil
	}
	counts, err := chatdb.Census(ctx, storesqlite.OpenReadOnly, env.Home)
	if err != nil {
		return change.Plan{}, err
	}
	r := recordedOf(env)
	owed := map[chatimport.Duty]int64{}
	for chatID, n := range counts {
		owed[r.Owed(chatID, n)]++
	}
	ranBefore := len(env.Earlier)+len(env.Notes) > 0
	plan = owedActions(owed)
	if !ranBefore && owed[chatimport.DutyConvert] > 0 {
		plan = backingUp(plan)
	}
	changedSince := ranBefore && !seen
	if plan.Empty() && changedSince {
		plan.Actions = []change.Action{{Kind: change.Record, Subject: "legacy files changed since the last run", Count: 1}}
	}
	return plan, nil
}

func recordedOf(
	env step.Env,
) chatimport.Recorded {
	return chatimport.Recorded{
		Marked: func(key string) (
			tally.Counts,
			bool,
		) {
			c, ok := env.Earlier[key]
			return c, ok
		},
		Noted: func(key string) (
			tally.Note,
			bool,
		) {
			n, ok := env.Notes[key]
			return n, ok
		},
	}
}

func owedActions(
	owed map[chatimport.Duty]int64,
) (
	plan change.Plan,
) {
	if n := owed[chatimport.DutyConvert]; n > 0 {
		plan.Actions = append(plan.Actions, change.Action{Kind: change.Convert, Subject: "legacy chats → chat ledger", Count: n})
	}
	if n := owed[chatimport.DutyCatchUp]; n > 0 {
		plan.Actions = append(plan.Actions, change.Action{
			Kind: change.Convert, Subject: "converted chats an older build added to", Count: n,
		})
	}
	return plan
}

func Settled(
	marks tally.Marks,
	notes map[string]tally.Note,
) bool {
	stamp, ran := notes[chatimport.StampKey]
	if !ran || stamp.Counts[chatimport.RetryingChats] > 0 {
		return false
	}
	for key := range notes {
		chatID, skipped := strings.CutPrefix(key, chatimport.SkippedKey(""))
		if skipped && !marks.Done(chatID) {
			return false
		}
	}
	return true
}

func backingUp(
	plan change.Plan,
) (
	rewriting change.Plan,
) {
	plan.RewritesState = true
	plan.BacksUp = []string{"chats/*/" + chatdb.PromptsDir}
	return plan
}
