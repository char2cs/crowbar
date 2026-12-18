package artifact_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/argument"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestArtifacts(t *testing.T) {
	t.Parallel()

	handoff := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Artifacts.Handoff(t.Context(), id)
			return err
		}
	}
	blob := func(id string) func(thread.Usecase) error {
		return func(usecase thread.Usecase) error {
			_, err := usecase.Artifacts.Blob(t.Context(), id, "ref")
			return err
		}
	}
	spy.RunErrCases(t, []spy.ErrCase{
		{Name: "handoff", Run: handoff("t1"), Calls: []string{"handoff t1"}},
		{Name: "handoff without thread", Run: handoff(""), Fail: argument.ErrThreadRequired},
		{Name: "blob", Run: blob("t1"), Calls: []string{"blob t1 ref"}},
		{Name: "blob without thread", Run: blob(""), Fail: argument.ErrThreadRequired},
	})
}

func TestTelemetryOnASurfaceWithoutTelemetryIsNotFound(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		noSurface bool
		found     bool
		calls     []string
	}{
		{name: "surface carries telemetry", found: true, calls: []string{"telemetry t1"}},
		{name: "surface carries none", noSurface: true, found: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fake := &spy.Agent{Found: true, NoTelemetrySurface: tt.noSurface}
			usecase := spy.NewUsecase(fake, &spy.Files{})

			_, found := usecase.Artifacts.Telemetry(t.Context(), "t1")

			assert.Equal(t, tt.found, found)
			assert.Equal(t, tt.calls, fake.Calls)
		})
	}
}

func TestTelemetry(t *testing.T) {
	t.Parallel()

	fake := &spy.Agent{Report: agent.Telemetry{}, Found: true, Summary: "summary", Data: []byte("blob")}
	usecase := spy.NewUsecase(fake, &spy.Files{})

	_, found := usecase.Artifacts.Telemetry(t.Context(), "t1")
	_, foundWithoutThread := usecase.Artifacts.Telemetry(t.Context(), "")
	handoff, handoffErr := usecase.Artifacts.Handoff(t.Context(), "t1")
	data, blobErr := usecase.Artifacts.Blob(t.Context(), "t1", "ref")

	require.NoError(t, handoffErr)
	require.NoError(t, blobErr)
	assert.True(t, found)
	assert.False(t, foundWithoutThread)
	assert.Equal(t, []string{"telemetry t1", "handoff t1", "blob t1 ref"}, fake.Calls)
	assert.Equal(t, "summary", handoff)
	assert.Equal(t, []byte("blob"), data)
}
