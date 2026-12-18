package session

import (
	"context"

	"github.com/char2cs/crowbar/api/tests/flows/fake/claude/internal/payload"
	"github.com/char2cs/crowbar/api/tests/flows/fake/script/sequence"
)

type stepHandler func(
	ctx context.Context,
	step sequence.Step,
	scope payload.Scope,
) error
