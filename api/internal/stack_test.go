package internal

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (s *stack) names() (
	names []string,
) {
	names = make([]string, len(s.opened))
	for i, opened := range s.opened {
		names[i] = opened.name
	}
	return names
}

var errStepFailed = errors.New("step failed")

type journal struct {
	events []string
}

func (j *journal) record(
	name string,
	next step,
) step {
	return step{
		name: name,
		open: func(
			ctx context.Context,
			e env,
			in layers,
		) (
			layers,
			closer,
			error,
		) {
			j.events = append(j.events, "open "+name)
			out, shut, err := next.open(ctx, e, in)
			if err != nil {
				return out, nil, err
			}
			return out, j.closing(name, shut), nil
		},
	}
}

func (j *journal) closing(
	name string,
	shut closer,
) closer {
	return func(ctx context.Context) error {
		j.events = append(j.events, "close "+name)
		if shut == nil {
			return nil
		}
		return shut(ctx)
	}
}

func (j *journal) step(
	name string,
	openErr error,
) step {
	return j.record(name, step{
		name: name,
		open: func(
			_ context.Context,
			_ env,
			in layers,
		) (
			layers,
			closer,
			error,
		) {
			return in, nil, openErr
		},
	})
}

func TestOpenStack_OpensInOrder(t *testing.T) {
	j := &journal{}

	s, err := openStack(t.Context(), env{}, []step{j.step("one", nil), j.step("two", nil), j.step("three", nil)})

	require.NoError(t, err)
	assert.Equal(t, []string{"one", "two", "three"}, s.names())
	assert.Equal(t, []string{"open one", "open two", "open three"}, j.events)
}

func TestOpenStack_ClosesInReverse(t *testing.T) {
	j := &journal{}
	s, err := openStack(t.Context(), env{}, []step{j.step("one", nil), j.step("two", nil)})
	require.NoError(t, err)
	j.events = nil

	require.NoError(t, s.close(t.Context()))

	assert.Equal(t, []string{"close two", "close one"}, j.events)
	assert.Empty(t, s.names())
}

func TestOpenStack_FailureClosesEarlierStepsInReverse(t *testing.T) {
	tests := map[string]struct {
		steps func(j *journal) []step
		want  []string
	}{
		"first step fails": {
			steps: func(j *journal) []step { return []step{j.step("one", errStepFailed), j.step("two", nil)} },
			want:  []string{"open one"},
		},
		"third step fails": {
			steps: func(j *journal) []step {
				return []step{j.step("one", nil), j.step("two", nil), j.step("three", errStepFailed), j.step("four", nil)}
			},
			want: []string{"open one", "open two", "open three", "close two", "close one"},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			j := &journal{}

			s, err := openStack(t.Context(), env{}, tc.steps(j))

			require.ErrorIs(t, err, errStepFailed)
			assert.Nil(t, s)
			assert.Equal(t, tc.want, j.events)
		})
	}
}
