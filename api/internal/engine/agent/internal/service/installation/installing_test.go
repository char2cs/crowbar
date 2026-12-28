package installation_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/service/installation"
)

const shippedID = "claude"

type preferences []string

func (p *preferences) Forget(
	_ context.Context,
	id string,
) error {
	*p = slices.DeleteFunc(*p, func(held string) bool { return held == id })
	return nil
}

type reportedDescriptors struct{}

func (reportedDescriptors) Reports(
	context.Context,
) (
	[]descriptor.Report,
	error,
) {
	return []descriptor.Report{{}}, nil
}

func (reportedDescriptors) Blocked(
	context.Context,
) (
	map[string]error,
	error,
) {
	return nil, nil
}

func (reportedDescriptors) Install(
	context.Context,
	[]byte,
) (
	string,
	error,
) {
	return "", errors.New("refused upload")
}

func (reportedDescriptors) Require(
	context.Context,
	string,
) error {
	return nil
}

func (reportedDescriptors) Remove(
	ctx context.Context,
	id string,
	inUse func(ctx context.Context, id string) (bool, error),
	forget func(ctx context.Context, id string) error,
) error {
	if used, err := inUse(ctx, id); used || err != nil {
		return errors.Join(errInUse, err)
	}
	return forget(ctx, id)
}

var (
	errInUse  = errors.New("in use")
	errModels = errors.New("cache is not writable")
)

type discovered struct {
	forgotten []string
	err       error
}

func (d *discovered) Forget(id string) error {
	d.forgotten = append(d.forgotten, id)
	return d.err
}

type usedProviders []string

func (u usedProviders) AwaitUnused(
	_ context.Context,
	providerID string,
) (
	used bool,
	err error,
) {
	return slices.Contains(u, providerID), nil
}

func TestDescriptors_ReportsTheShippedOnesAndRefusesAnUpload(t *testing.T) {
	descriptors := installation.New(installation.Deps{Gate: reportedDescriptors{}})

	reports, err := descriptors.Descriptors(t.Context())
	_, uploadErr := descriptors.UploadDescriptor(t.Context(), []byte("junk"))

	require.NoError(t, err)
	assert.NotEmpty(t, reports)
	require.Error(t, uploadErr)
}

func TestDescriptorsRemoveDescriptor(t *testing.T) {
	tests := []struct {
		name          string
		used          usedProviders
		models        *discovered
		wantErr       error
		wantForgotten []string
		wantLeft      preferences
	}{
		{name: "forgets its models and its preference", models: &discovered{}, wantForgotten: []string{"mine"}, wantLeft: preferences{shippedID}},
		{name: "a running session keeps everything", used: usedProviders{"mine"}, models: &discovered{}, wantErr: errInUse, wantLeft: preferences{"mine", shippedID}},
		{name: "a failure to forget its models keeps its preference", models: &discovered{err: errModels}, wantErr: errModels, wantForgotten: []string{"mine"}, wantLeft: preferences{"mine", shippedID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			left := preferences{"mine", shippedID}
			descriptors := installation.New(installation.Deps{Gate: reportedDescriptors{}, Choices: &left, Models: tt.models, Runners: tt.used})

			err := descriptors.RemoveDescriptor(t.Context(), "mine")

			require.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.wantForgotten, tt.models.forgotten)
			assert.Equal(t, tt.wantLeft, left)
		})
	}
}
