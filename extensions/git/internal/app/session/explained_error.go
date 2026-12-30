package session

import (
	"errors"

	"github.com/char2cs/crowbar/extensions/git/internal/wording"
	"github.com/char2cs/crowbar/extensions/guest/answer"
	"github.com/char2cs/crowbar/extensions/guest/invocation"
	"github.com/char2cs/crowbar/extensions/guest/problem"
	"github.com/char2cs/crowbar/extensions/guest/route"
)

type explainedError struct {
	shown problem.Error
	cause error
}

func (e explainedError) Error() string {
	return e.shown.Error()
}

func (e explainedError) Unwrap() []error {
	return []error{e.shown, e.cause}
}

func Explaining(
	warn func(string),
	actions map[string]route.ActionFunc,
) (explaining map[string]route.ActionFunc) {
	explaining = make(map[string]route.ActionFunc, len(actions))
	for id, action := range actions {
		explaining[id] = explainingAction(warn, id, action)
	}
	return explaining
}

func explainingAction(
	warn func(string),
	id string,
	action route.ActionFunc,
) route.ActionFunc {
	return func(
		call invocation.Call,
		values string,
	) (
		result answer.ActionResult,
		err error,
	) {
		result, err = action(call, values)
		return result, explain(warn, id, err)
	}
}

func explain(
	warn func(string),
	id string,
	cause error,
) error {
	var shown problem.Error
	if cause == nil || errors.As(cause, &shown) {
		return cause
	}
	warn(id + ": " + cause.Error())
	return explainedError{shown: problem.Failed(wording.Readable(cause)), cause: cause}
}
