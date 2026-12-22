package extkit

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/extkit/killwrite"
	"github.com/char2cs/crowbar/api/tests/extkit/offon"
	"github.com/char2cs/crowbar/api/tests/extkit/redeliver"
	"github.com/char2cs/crowbar/api/tests/extkit/rerun"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/subject"
)

type Step struct {
	Name string
	Run  func(context.Context) error
}

func Steps(
	sess *session.Session,
	subj subject.Subject,
) (
	steps []Step,
) {
	steps = append(steps, Step{Name: "OffOn", Run: func(ctx context.Context) error { return offon.OffOn(ctx, sess, subj) }})
	for _, id := range subj.Actions {
		steps = append(steps, Step{Name: "Rerun/" + id, Run: func(ctx context.Context) error { return rerun.Rerun(ctx, sess, actionsOf(subj, id)) }})
	}
	for _, event := range subj.Events {
		steps = append(steps, Step{Name: "Redeliver/" + event, Run: func(ctx context.Context) error { return redeliver.Redeliver(ctx, sess, eventsOf(subj, event)) }})
	}
	return append(steps, Step{Name: "KillWrite", Run: func(ctx context.Context) error { return killwrite.Write(ctx, sess, subj) }})
}

func actionsOf(
	subj subject.Subject,
	id string,
) subject.Subject {
	subj.Actions = []string{id}
	return subj
}

func eventsOf(
	subj subject.Subject,
	event string,
) subject.Subject {
	subj.Events = []string{event}
	return subj
}
