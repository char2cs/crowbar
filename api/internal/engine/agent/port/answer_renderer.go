package port

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
)

type AnswerRenderer interface {
	AnswerCapability(
		kind string,
	) (
		model.AnswerCapability,
		bool,
	)
	RenderAnswer(
		kind string,
		raw []byte,
		decision model.AnswerDecision,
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
