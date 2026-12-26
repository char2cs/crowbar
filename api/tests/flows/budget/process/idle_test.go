package process

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

func extensions(
	desired string,
	instances ...string,
) func(binding.Request) string {
	calls := 0
	return func(
		request binding.Request,
	) string {
		if request.Path == permissionsPath {
			return `[]`
		}
		if request.Path == extensionsPath {
			return `{"extensions":[{"id":"git","desired":"` + desired + `"}]}`
		}
		answer := instances[min(calls, len(instances)-1)]
		calls++
		return `{"instances":` + answer + `}`
	}
}

func TestInstallRequiresEveryExtensionEnabled(t *testing.T) {
	open := &fakeSession{answer: extensions(enabledState, "0")}
	require.NoError(t, install(nil)(context.Background(), open))
	require.ErrorIs(t, install([]string{"/a"})(context.Background(), open), errNotInstalled)
	require.Contains(t, open.asked, `POST /v1/extensions {"path":"/a"}`)
}

func TestAwaitUnloadedWaitsForNoLiveInstance(t *testing.T) {
	open := &fakeSession{answer: extensions(enabledState, "2", "1", "0")}
	require.NoError(t, awaitUnloaded(context.Background(), open))
	require.Len(t, open.asked, 4)
}

func TestAwaitUnloadedFailsWhileAnInstanceStaysLive(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	answer := extensions(enabledState, "1")
	open := &fakeSession{answer: func(
		request binding.Request,
	) string {
		if request.Path != extensionsPath {
			cancel()
		}
		return answer(request)
	}}
	require.ErrorIs(t, awaitUnloaded(ctx, open), context.Canceled)
}

func TestUnloadGitDisablesIt(t *testing.T) {
	open := &fakeSession{answer: func(binding.Request) string { return `{}` }}
	require.NoError(t, unloadGit(context.Background(), open))
	require.Equal(t, []string{"POST " + disableGitPath}, open.asked)
}

func TestIdleNeedsAnEngine(t *testing.T) {
	p := &probe{config: brokenConfig(t), root: t.TempDir()}
	verdict, err := p.idle(context.Background())
	require.ErrorContains(t, err, "clean engine")
	require.Error(t, verdict.Err())
}

func TestMedianIgnoresTheOutliers(t *testing.T) {
	require.Equal(t, int64(5), median([]int64{9, 1, 5, 4, 100}))
}
