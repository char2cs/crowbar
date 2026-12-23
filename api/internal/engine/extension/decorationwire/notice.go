package decorationwire

import (
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type Notice struct {
	Text   string      `json:"text"`
	Tone   string      `json:"tone"`
	Action *string     `json:"action,omitempty"`
	TurnID *string     `json:"turnId,omitempty"`
	Params [][2]string `json:"params"`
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
		Params: pairsOf(notice.Params),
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
		Params: witPairs(n.Params),
	}, nil
}

func pairsOf(
	params []witabi.Tuple2[string, string],
) (
	pairs [][2]string,
) {
	pairs = make([][2]string, 0, len(params))
	for _, param := range params {
		pairs = append(pairs, [2]string{param.F0, param.F1})
	}
	return pairs
}

func witPairs(
	pairs [][2]string,
) (
	params []witabi.Tuple2[string, string],
) {
	params = make([]witabi.Tuple2[string, string], 0, len(pairs))
	for _, pair := range pairs {
		params = append(params, witabi.Tuple2[string, string]{F0: pair[0], F1: pair[1]})
	}
	return params
}
