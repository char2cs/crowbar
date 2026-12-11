package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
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
	runErrCases(t, []errCase{
		{name: "handoff", run: handoff("t1"), calls: []string{"handoff t1"}},
		{name: "handoff without thread", run: handoff(""), fail: thread.ErrThreadRequired},
		{name: "blob", run: blob("t1"), calls: []string{"blob t1 ref"}},
		{name: "blob without thread", run: blob(""), fail: thread.ErrThreadRequired},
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

			fake := &fakeAgent{found: true, noTelemetrySurface: tt.noSurface}
			usecase := newUsecase(fake, &fakeFiles{})

			_, found := usecase.Artifacts.Telemetry(t.Context(), "t1")

			assert.Equal(t, tt.found, found)
			assert.Equal(t, tt.calls, fake.calls)
		})
	}
}

func TestTelemetry(t *testing.T) {
	t.Parallel()

	fake := &fakeAgent{telemetry: agent.Telemetry{}, found: true, handoff: "summary", data: []byte("blob")}
	usecase := newUsecase(fake, &fakeFiles{})

	_, found := usecase.Artifacts.Telemetry(t.Context(), "t1")
	_, foundWithoutThread := usecase.Artifacts.Telemetry(t.Context(), "")
	handoff, handoffErr := usecase.Artifacts.Handoff(t.Context(), "t1")
	data, blobErr := usecase.Artifacts.Blob(t.Context(), "t1", "ref")

	require.NoError(t, handoffErr)
	require.NoError(t, blobErr)
	assert.True(t, found)
	assert.False(t, foundWithoutThread)
	assert.Equal(t, []string{"telemetry t1", "handoff t1", "blob t1 ref"}, fake.calls)
	assert.Equal(t, "summary", handoff)
	assert.Equal(t, []byte("blob"), data)
}
