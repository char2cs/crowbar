package extkit

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/extkit/killwrite"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/offon"
	"github.com/char2cs/crowbar/api/tests/extkit/redeliver"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

func Steps(
	sess *session.Session,
	subj manifest.Subject,
) (
	steps []Step,
) {
	steps = append(steps, Step{Name: "OffOn", Run: func(ctx context.Context) error { return offon.OffOn(ctx, sess, subj) }})
	for _, id := range subj.Actions {
		steps = append(steps, Step{Name: "Rerun/" + id, Run: func(ctx context.Context) error { return Rerun(ctx, sess, actionsOf(subj, id)) }})
	}
	for _, event := range subj.Events {
		steps = append(steps, Step{Name: "Redeliver/" + event, Run: func(ctx context.Context) error { return redeliver.Redeliver(ctx, sess, eventsOf(subj, event)) }})
	}
	return append(steps, Step{Name: "KillWrite", Run: func(ctx context.Context) error { return killwrite.Write(ctx, sess, subj) }})
}

func actionsOf(
	subj manifest.Subject,
	id string,
) manifest.Subject {
	subj.Actions = []string{id}
	return subj
}

func eventsOf(
	subj manifest.Subject,
	event string,
) manifest.Subject {
	subj.Events = []string{event}
	return subj
}
