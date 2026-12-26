package decorationwire

import (
	"maps"
	"slices"

	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Notice struct {
	Text   string            `json:"text"`
	Tone   string            `json:"tone"`
	Action *string           `json:"action,omitempty"`
	TurnID *string           `json:"turnId,omitempty"`
	Params map[string]string `json:"params"`
}

func FromNotice(
	notice wittypes.Notice,
) (
	wired Notice,
	err error,
) {
	tone, err := toneName(notice.Tone)
	if err != nil {
		return wired, err
	}
	return Notice{
		Text:   notice.Text,
		Tone:   tone,
		Action: notice.Action,
		TurnID: notice.TurnId,
		Params: objectOf(notice.Params),
	}, nil
}

func (n Notice) Wit() (
	notice wittypes.Notice,
	err error,
) {
	tone, err := toneValue(n.Tone)
	if err != nil {
		return notice, err
	}
	return wittypes.Notice{
		Text:   n.Text,
		Tone:   tone,
		Action: n.Action,
		TurnId: n.TurnID,
		Params: sortedByName(n.Params),
	}, nil
}

func objectOf(
	params []witabi.Tuple2[string, string],
) (
	object map[string]string,
) {
	object = make(map[string]string, len(params))
	for _, param := range params {
		object[param.F0] = param.F1
	}
	return object
}

func sortedByName(
	object map[string]string,
) (
	params []witabi.Tuple2[string, string],
) {
	params = make([]witabi.Tuple2[string, string], 0, len(object))
	for _, name := range slices.Sorted(maps.Keys(object)) {
		params = append(params, witabi.Tuple2[string, string]{F0: name, F1: object[name]})
	}
	return params
}
