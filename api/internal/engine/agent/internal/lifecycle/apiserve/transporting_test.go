package apiserve_test

import (
	"context"
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/lifecycle/apiserve"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/flow"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/spawn/step"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/spawn"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/thread/link"

	"github.com/stretchr/testify/require"
)

func TestApiserveTransportForSurfaceWithoutTransport(t *testing.T) {
	h := apiserve.NewSpawnHarness(t)
	prepared, err := h.Prepare.Run(context.Background(), "t1", "codex", "r1", step.Input{})
	require.NoError(t, err)
	assembled, err := h.Assemble.Run(context.Background(), prepared)
	require.NoError(t, err)
	require.Empty(t, assembled.AttachArgv)
	require.Empty(t, assembled.Template.Session)
}

type refusingStart struct{ err error }

func (s refusingStart) Start(
	context.Context,
	string,
	*spawn.AliasDescriptor,
	template.Values,
) (
	*link.Conn[protocol.Conn, *spawn.AliasDescriptor],
	context.Context,
	error,
) {
	return nil, nil, s.err
}

func TestApiserveTransportForSurfaceStopsWhenTheProgramCannotStart(t *testing.T) {
	refused := flow.NewNotStarted(problem.FailedDependency, "no codex", errors.New("boom"))
	d, err := descriptor.New(t.TempDir()).Get(context.Background(), "codex", nil)
	require.NoError(t, err)
	transport := apiserve.NewTransport(refusingStart{err: refused}, nil, nil, nil, nil)

	argv, err := transport.ForSurface(context.Background(), "r1", d, template.Values{ChatID: "t1"}, "", "")

	require.Same(t, refused, err)
	require.Empty(t, argv)
}

func TestApiserveTransportForSurfaceKeepsTheErrorChainOutOfTheNotice(
	t *testing.T,
) {
	chain := errors.New("lifecycle: api transport: write the mcp files: open /x: permission denied")
	d, err := descriptor.New(t.TempDir()).Get(context.Background(), "claude", nil)
	require.NoError(t, err)
	unnamed := *d
	unnamed.ID, unnamed.DisplayName = "my-agent", ""
	var said []string
	divide := func(
		_ context.Context,
		_ string,
		_ string,
		detail string,
	) {
		said = append(said, detail)
	}
	transport := apiserve.NewTransport(refusingStart{err: chain}, nil, nil, nil, divide)

	for _, asked := range []*descriptor.Descriptor{d, &unnamed} {
		_, err = transport.ForSurface(context.Background(), "r1", asked, template.Values{ChatID: "t1"}, "", "")
		require.NoError(t, err)
	}

	require.Equal(t, []string{
		"Crowbar could not connect to " + d.DisplayName + ". Stop the chat and send again to retry.",
		"Crowbar could not connect to My Agent. Stop the chat and send again to retry.",
	}, said)
}
