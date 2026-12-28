package dispatch_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/supplier"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/terminal"

	"github.com/char2cs/crowbar/api/internal/engine/agent/port/env"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/runnerexit"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/progress"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/table"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/graph/internal/dispatch"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/revive"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/delivery"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/answer"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/injection"
	termwait "github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/termwait"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/prompt/typed"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/store"
)

type idleHost struct {
	env.Paths
	supplier.Providers
}

func (idleHost) AttachmentsDir(
	string,
	string,
) string {
	return ""
}

func (idleHost) Home() (
	string,
	error,
) {
	return "", nil
}

func (idleHost) Spawn(
	context.Context,
	string,
	string,
	delivery.SpawnInput,
) (
	string,
	error,
) {
	return "", nil
}

func (idleHost) Screen(
	string,
) (
	terminal.ScreenState,
	error,
) {
	return terminal.ScreenState{}, nil
}

func (idleHost) Await(
	context.Context,
	string,
	func(terminal.ScreenState) bool,
) error {
	return nil
}

func (idleHost) AtWork(
	*mapping.AliasDescriptor,
	string,
) bool {
	return false
}

func (idleHost) LoseAPISession(
	context.Context,
	string,
	model.Runner,
	string,
	error,
) {
}

func (idleHost) SetSelection(
	context.Context,
	string,
	string,
	string,
) error {
	return nil
}

func (idleHost) Interrupt(
	context.Context,
	model.Runner,
) bool {
	return false
}

func TestNewPromptStages_HandsTheSenderToTheReviveCarrier(t *testing.T) {
	var carried *prompt.Prompt
	stages := dispatch.NewPromptStages(
		&store.Store{}, &store.Store{}, nil, nil, nil, nil, nil, table.NewTable[runnerexit.Exit](), progress.NewPhases(nil), registry.NewConns[*link.Conn[protocol.Conn, *spawn.AliasDescriptor]](), nil, nil, nil, idleHost{}, nil, nil, idleHost{}, &answer.Desk{}, typed.NewMarks(), injection.NewRegistry(), nil, idleHost{}, idleHost{}, termwait.Watcher{}, nil, idleHost{}, idleHost{}, idleHost{}, idleHost{},
		func(sending *prompt.Prompt) revive.Carrier[delivery.Plan[*mapping.AliasDescriptor]] {
			carried = sending
			return nil
		},
	)

	assert.Same(t, stages.Prompt, carried)
}
