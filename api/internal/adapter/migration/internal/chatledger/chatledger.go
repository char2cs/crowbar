package chatledger

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/convert"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/read"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger/run"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb/chat"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
)

func Impl() (
	impl apply.Routine,
) {
	return run.Impl(deps())
}

func deps() run.Deps {
	return run.Deps{
		OpenSource: openSource,
		Chat:       convert.Chat,
		AtRest:     convert.AtRest,
		Adopted:    adopted,
	}
}

func openSource(
	ctx context.Context,
	h home.Home,
) (
	run.Source,
	error,
) {
	source, err := read.OpenSource(ctx, h)
	if err != nil {
		return nil, err
	}
	return source, nil
}

func adopted(
	legacyChat chat.Chat,
) map[string]struct{} {
	return read.Adopted(legacyChat)
}
