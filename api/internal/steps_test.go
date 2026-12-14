package internal

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/hooklistener"
	"github.com/char2cs/crowbar/api/internal/core/hookurl"
)

func stepNames(
	steps []step,
) (
	names []string,
) {
	names = make([]string, len(steps))
	for i, s := range steps {
		names[i] = s.name
	}
	return names
}

func TestBuildSteps_FollowTheRFCOrder(t *testing.T) {
	assert.Equal(t, []string{
		"adapter", "bus", "repositories", "workbench", "mcp", "registry", "toolset", "hooks",
		"agent", "broker", "wasm", "extension", "migrate", "app", "reconcile", "hub", "api",
	}, stepNames(buildSteps()))
}

func TestBuildSteps_ConstructionOrderIsRecordedAndReleasedInReverse(t *testing.T) {
	j := &journal{}
	var recorded []step
	for _, s := range buildSteps() {
		recorded = append(recorded, j.record(s.name, s))
	}
	s, err := openStack(t.Context(), testEnv(t), recorded)
	require.NoError(t, err)
	require.NoError(t, s.close(context.WithoutCancel(t.Context())))

	names := stepNames(buildSteps())
	want := make([]string, 0, 2*len(names))
	for _, name := range names {
		want = append(want, "open "+name)
	}
	for i := len(names) - 1; i >= 0; i-- {
		want = append(want, "close "+names[i])
	}
	assert.Equal(t, want, j.events)
}

func TestBuildSteps_AFailureAfterTheExtensionReleasesTheBrokerAndTheRuntime(t *testing.T) {
	e := testEnv(t)
	var seen layers
	boom := step{name: "boom", open: func(
		_ context.Context,
		_ env,
		in layers,
	) (
		layers,
		closer,
		error,
	) {
		seen = in
		return in, nil, errStepFailed
	}}

	s, err := openStack(t.Context(), e, append(stepsThrough(t, "extension"), boom))

	require.ErrorIs(t, err, errStepFailed)
	assert.Nil(t, s)
	require.NotNil(t, seen.state)
	_, statErr := seen.state.Stat(".")
	assert.Error(t, statErr, "the run directory root is closed")
}

func TestBuildSteps_PublishTheHookURLBeforeAnyAgentIsBuilt(t *testing.T) {
	e := testEnv(t)
	steps := stepsThrough(t, "agent")
	agent := steps[len(steps)-1]
	var published string
	var readErr error
	var listening *hooklistener.Listener
	steps[len(steps)-1] = step{name: agent.name, open: func(
		ctx context.Context,
		e env,
		in layers,
	) (
		layers,
		closer,
		error,
	) {
		published, readErr = hookurl.Read(e.home.Root())
		listening = in.hooks
		return agent.open(ctx, e, in)
	}}

	s, err := openStack(t.Context(), e, steps)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, s.close(context.WithoutCancel(t.Context()))) })

	require.NoError(t, readErr)
	require.NotNil(t, listening)
	assert.Equal(t, listening.URL(), published)
}
