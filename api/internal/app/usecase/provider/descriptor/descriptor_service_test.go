package descriptor_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/usecase/provider/descriptor"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	enginedescriptor "github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

var errEngine = errors.New("engine failed")

type fakeEngine struct {
	reports  []enginedescriptor.Report
	uploaded []byte
	err      error
}

func (f *fakeEngine) Descriptors(
	_ context.Context,
) (
	reports []enginedescriptor.Report,
	err error,
) {
	return f.reports, f.err
}

func (f *fakeEngine) UploadDescriptor(
	_ context.Context,
	raw []byte,
) (
	id string,
	err error,
) {
	f.uploaded = raw
	return "uploaded", f.err
}

func TestDescriptorsMapToTheEngine(t *testing.T) {
	t.Parallel()

	engine := &fakeEngine{reports: []enginedescriptor.Report{{ID: "claude"}}}

	reports, err := descriptor.New(engine).Descriptors(t.Context())

	require.NoError(t, err)
	assert.Equal(t, engine.reports, reports)
}

func TestUploadHandsTheDescriptorToTheEngine(t *testing.T) {
	t.Parallel()

	engine := &fakeEngine{}

	id, err := descriptor.New(engine).UploadDescriptor(t.Context(), []byte("id: x"))

	require.NoError(t, err)
	assert.Equal(t, "uploaded", id)
	assert.Equal(t, []byte("id: x"), engine.uploaded)
}

func TestUploadRefusesAnEmptyDescriptor(t *testing.T) {
	t.Parallel()

	engine := &fakeEngine{}

	_, err := descriptor.New(engine).UploadDescriptor(t.Context(), nil)

	assert.Equal(t, problem.InvalidArgument, problem.CodeOf(err))
	assert.Nil(t, engine.uploaded)
}

func TestEngineErrorsAreWrapped(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		call func(descriptor.Descriptor) error
	}{
		{name: "descriptors", call: func(d descriptor.Descriptor) error { _, err := d.Descriptors(t.Context()); return err }},
		{name: "upload", call: func(d descriptor.Descriptor) error {
			_, err := d.UploadDescriptor(t.Context(), []byte("x"))
			return err
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			require.ErrorIs(t, tc.call(descriptor.New(&fakeEngine{err: errEngine})), errEngine)
		})
	}
}
