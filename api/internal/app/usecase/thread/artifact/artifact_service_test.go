package artifact_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/artifact"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/model/threadargument"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestArtifacts(t *testing.T) {
	t.Parallel()

	handoff := func(id string) func(artifact.Artifact) error {
		return func(usecase artifact.Artifact) error {
			_, err := usecase.Handoff(t.Context(), id)
			return err
		}
	}
	blob := func(id string) func(artifact.Artifact) error {
		return func(usecase artifact.Artifact) error {
			_, err := usecase.Blob(t.Context(), id, "ref")
			return err
		}
	}
	runErrCases(t, []errCase{
		{Name: "handoff", Run: handoff("t1"), Calls: []string{"handoff t1"}},
		{Name: "handoff without thread", Run: handoff(""), Fail: threadargument.ErrThreadRequired},
		{Name: "blob", Run: blob("t1"), Calls: []string{"blob t1 ref"}},
		{Name: "blob without thread", Run: blob(""), Fail: threadargument.ErrThreadRequired},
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

			fake := &fakeEngine{Found: true, NoTelemetrySurface: tt.noSurface}
			usecase := newService(fake)

			_, found := usecase.Telemetry(t.Context(), "t1")

			assert.Equal(t, tt.found, found)
			assert.Equal(t, tt.calls, fake.Calls)
		})
	}
}

func TestTelemetry(t *testing.T) {
	t.Parallel()

	fake := &fakeEngine{Report: agent.Telemetry{}, Found: true, Summary: "summary", Data: []byte("blob")}
	usecase := newService(fake)

	_, found := usecase.Telemetry(t.Context(), "t1")
	_, foundWithoutThread := usecase.Telemetry(t.Context(), "")
	handoff, handoffErr := usecase.Handoff(t.Context(), "t1")
	data, blobErr := usecase.Blob(t.Context(), "t1", "ref")

	require.NoError(t, handoffErr)
	require.NoError(t, blobErr)
	assert.True(t, found)
	assert.False(t, foundWithoutThread)
	assert.Equal(t, []string{"telemetry t1", "handoff t1", "blob t1 ref"}, fake.Calls)
	assert.Equal(t, "summary", handoff)
	assert.Equal(t, []byte("blob"), data)
}

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	Err                error
	Calls              []string
	Data               []byte
	Summary            string
	Report             agent.Telemetry
	NoTelemetrySurface bool
	Found              bool
}

func (f *fakeEngine) record(
	format string,
	args ...any,
) error {
	f.Calls = append(f.Calls, fmt.Sprintf(format, args...))
	return f.Err
}

func (f *fakeEngine) Telemetry(
	threadID string,
) (
	agent.Telemetry,
	bool,
) {
	_ = f.record("telemetry %s", threadID)
	return f.Report, f.Found
}

func (f *fakeEngine) TelemetryOnSurface(
	_ context.Context,
	_ string,
) bool {
	return !f.NoTelemetrySurface
}

func (f *fakeEngine) Handoff(
	_ context.Context,
	threadID string,
) (
	string,
	error,
) {
	return f.Summary, f.record("handoff %s", threadID)
}

func (f *fakeEngine) Blob(
	_ context.Context,
	threadID string,
	ref string,
) (
	[]byte,
	error,
) {
	return f.Data, f.record("blob %s %s", threadID, ref)
}

func newService(
	fake *fakeEngine,
) artifact.Artifact {
	return artifact.New(fake, fake)
}

type errCase struct {
	Name  string
	Run   func(artifact.Artifact) error
	Fail  error
	Calls []string
}

func runErrCases(
	t *testing.T,
	cases []errCase,
) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()

			checkCase(t, tc)
		})
	}
}

func checkCase(
	t *testing.T,
	tc errCase,
) {
	t.Helper()
	fake := &fakeEngine{}
	err := tc.Run(newService(fake))
	if tc.Fail != nil {
		require.ErrorIs(t, err, tc.Fail)
		assert.Empty(t, fake.Calls)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, tc.Calls, fake.Calls)

	failing := &fakeEngine{Err: errEngine}
	require.ErrorIs(t, tc.Run(newService(failing)), errEngine)
}
