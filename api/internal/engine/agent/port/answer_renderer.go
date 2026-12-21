package port

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/answer"
)

type AnswerRenderer interface {
	AnswerCapability(
		kind string,
	) (
		answer.Capability,
		bool,
	)
	RenderAnswer(
		kind string,
		raw []byte,
		decision answer.Decision,
	) (
		[]byte,
		error,
	)
	ToolDenial(
		reason string,
	) (
		stdout string,
		ok bool,
	)
}
