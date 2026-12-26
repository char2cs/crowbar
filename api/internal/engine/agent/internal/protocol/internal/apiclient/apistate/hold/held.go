package hold

import "github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/apiframe"

func Withdraw(
	remembered map[string]string,
	literals map[string]struct{},
	capture map[string]string,
) (
	prior map[string]apiframe.HeldValue,
) {
	if len(capture) == 0 {
		return nil
	}
	prior = make(map[string]apiframe.HeldValue, len(capture))
	for field := range capture {
		value, held := remembered[field]
		_, literal := literals[field]
		prior[field] = apiframe.HeldValue{Value: value, Literal: literal, Held: held}
		delete(remembered, field)
		delete(literals, field)
	}
	return prior
}

func Restore(
	remembered map[string]string,
	literals map[string]struct{},
	field string,
	prior apiframe.HeldValue,
) {
	if !prior.Held {
		return
	}
	remembered[field] = prior.Value
	if prior.Literal {
		literals[field] = struct{}{}
		return
	}
	delete(literals, field)
}
