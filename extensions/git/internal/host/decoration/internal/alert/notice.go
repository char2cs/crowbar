package alert

import (
	"go.bytecodealliance.org/cm"

	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/option"
	"github.com/char2cs/crowbar/extensions/git/internal/host/decoration/internal/surface"
)

const surfaceNotices = "thread.notices"

type notice struct {
	text   string
	tone   string
	action string
	turnID string
	params [][2]string
}

func (n notice) encode() types.Decoration {
	return types.DecorationNotice(types.Notice{
		Text:   n.text,
		Tone:   option.ToneOf(n.tone),
		Action: option.TextOf(n.action),
		TurnID: option.TextOf(n.turnID),
		Params: cm.ToList(n.params),
	})
}

func (n notice) Set(
	store surface.Client,
	thread string,
) error {
	return store.Set(types.TargetThread(thread), surfaceNotices, []types.Decoration{n.encode()})
}

func noticeOf(wire types.Notice) notice {
	return notice{
		text:   wire.Text,
		tone:   wire.Tone.String(),
		action: option.StringOf(wire.Action),
		turnID: option.StringOf(wire.TurnID),
		params: wire.Params.Slice(),
	}
}

func paramPairs[T any](
	params []T,
	pair func(T) [2]string,
) (pairs [][2]string) {
	pairs = make([][2]string, 0, len(params))
	for _, param := range params {
		pairs = append(pairs, pair(param))
	}
	return pairs
}
