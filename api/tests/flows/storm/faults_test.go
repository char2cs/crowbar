package storm_test

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/provider"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/fault/mount"
	"github.com/char2cs/crowbar/api/tests/flows/fault/slowfs"
	"github.com/char2cs/crowbar/api/tests/flows/storm"
)

const (
	faultDeadline   = 5 * time.Minute
	stopDeadline    = 15 * time.Second
	hangAdvance     = 36 * time.Minute
	hangPoll        = 250 * time.Millisecond
	hangRecovery    = time.Minute
	providerScripts = "../fixture/providers"
)

func attempt(
	ctx context.Context,
	rig *storm.Rig,
	action string,
	args map[string]any,
) (
	answer client.Response,
	err error,
) {
	request, err := rig.Resolve(daemon.V1, action, args)
	if err != nil {
		return answer, err
	}
	return rig.Do(ctx, request)
}

func call(
	ctx context.Context,
	t *testing.T,
	rig *storm.Rig,
	action string,
	args map[string]any,
) client.Response {
	t.Helper()
	answer, err := attempt(ctx, rig, action, args)
	require.NoError(t, err)
	return answer
}

func countOf(
	states []string,
	want string,
) (
	count int,
) {
	for _, state := range states {
		if state == want {
			count++
		}
	}
	return count
}

func namedCount(
	t *testing.T,
	listed client.Response,
	name string,
) int {
	t.Helper()
	count, err := storm.Named(listed.Body, name)
	require.NoError(t, err)
	return count
}

func seeded(
	ctx context.Context,
	t *testing.T,
	rig *storm.Rig,
) storm.World {
	t.Helper()
	world, err := storm.Seed(ctx, envOver(t, rig))
	require.NoError(t, err)
	return world
}

func TestBuildShimYieldsAGitThatAnswersVersion(t *testing.T) {
	dir, err := storm.BuildShim(context.Background(), "../../..", t.TempDir())
	require.NoError(t, err)
	output, err := exec.CommandContext(t.Context(), filepath.Join(dir, "git"), "--version").Output()
	require.NoError(t, err)
	require.Contains(t, string(output), "git version")
}

func TestBuildShimReportsABuildFailure(t *testing.T) {
	_, err := storm.BuildShim(context.Background(), t.TempDir(), t.TempDir())
	require.ErrorContains(t, err, "build git shim")
}

func TestFillDiskRefusesAVolumeThatIsNotLimited(t *testing.T) {
	dir := t.TempDir()
	free, err := storm.FillDisk(dir)
	require.ErrorIs(t, err, storm.ErrNeverFull)
	require.Nil(t, free)
	require.NoFileExists(t, filepath.Join(dir, "ballast"))
}

func TestFillDiskOnALimitedVolume(t *testing.T) {
	dir := t.TempDir()
	release, err := storm.MountDiskFull(context.Background(), dir)
	if err != nil {
		require.ErrorIs(t, err, mount.ErrMountDenied)
		t.Skipf("mounting is not permitted here: %v", err)
	}
	t.Cleanup(func() { require.NoError(t, release(context.Background())) })

	free, err := storm.FillDisk(dir)
	require.NoError(t, err)
	require.Error(t, os.WriteFile(filepath.Join(dir, "more"), make([]byte, 1<<20), 0o600))

	require.NoError(t, free())
	require.NoError(t, os.WriteFile(filepath.Join(dir, "more"), make([]byte, 1<<20), 0o600))
}

func TestMountSlowServesTheBackingDirectory(t *testing.T) {
	dir := t.TempDir()
	release, err := storm.MountSlow(context.Background(), dir)
	if err != nil {
		require.ErrorIs(t, err, slowfs.ErrFuseUnavailable)
		t.Skipf("FUSE is not available here: %v", err)
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "file"), []byte("x"), 0o600))
	require.NoError(t, release(context.Background()))
	require.FileExists(t, dir+".backing/file")
}

func TestHangingGitReachesTheCallDeadlineAndTheEngineStaysUp(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), faultDeadline)
	defer cancel()
	shims, err := storm.BuildShim(ctx, "../../..", t.TempDir())
	require.NoError(t, err)
	rig := startRig(t, storm.Config{Path: shims + string(os.PathListSeparator) + os.Getenv(sandbox.EnvPath)})
	world := seeded(ctx, t, rig)
	repo, err := stage.BuildRepo(ctx, world.SpaceDir, stage.RepoSpec{Commits: 1})
	require.NoError(t, err)
	added := call(ctx, t, rig, "git.action", map[string]any{
		"actionId": "git.add-repo", "origin": "user", "spaceId": world.SpaceID,
		"values": map[string]any{"path": repo.Path, "name": "hung"},
	})
	require.Equal(t, http.StatusOK, added.Status)
	repoFolder, err := storm.RepoFolder(call(ctx, t, rig, "home.folder.list", map[string]any{"projectId": world.SpaceID}).Body)
	require.NoError(t, err)

	first := uuid.NewString()
	for _, request := range []struct {
		id     string
		parent string
		values map[string]any
	}{
		{id: first, values: map[string]any{"where": "this-worktree"}},
		{id: uuid.NewString(), parent: first, values: map[string]any{"where": "new-branch", "name": "feature/hung"}},
	} {
		args := map[string]any{
			"projectId": world.SpaceID, "id": request.id, "folder": repoFolder, "provider": "claude",
			"footers": []map[string]any{{"ext": "git", "submit": "git.new-thread", "values": request.values}},
		}
		if request.parent != "" {
			args["parentThreadId"] = request.parent
		}
		require.Equal(t, http.StatusCreated, call(ctx, t, rig, "thread.create", args).Status)
	}

	listStates := func() (
		[]string,
		error,
	) {
		tree, err := attempt(ctx, rig, "home.folder.list", map[string]any{"projectId": world.SpaceID})
		if err != nil {
			return nil, err
		}
		return storm.FolderStates(tree.Body)
	}
	hasState := func(want string) bool {
		states, err := listStates()
		return err == nil && slices.Contains(states, want)
	}
	require.Eventually(t, func() bool { return hasState("busy") }, hangRecovery, hangPoll, "the worktree folder never turned busy")
	require.Eventually(t, func() bool {
		return rig.Advance(ctx, hangAdvance) == nil && hasState("failed")
	}, hangRecovery, hangPoll, "the hanging git call never reached its wall-clock stop")
	states, err := listStates()
	require.NoError(t, err)

	require.NoError(t, rig.Healthy(ctx))
	require.Equal(t, http.StatusOK, call(ctx, t, rig, "space.list", nil).Status)
	require.Equal(t, 1, countOf(states, "failed"), "the folder of the hung call is failed in place: %v", states)
	require.Zero(t, countOf(states, "busy"), "no folder stays busy: %v", states)
}

func TestSilentProviderStopIsBoundedAndTheThreadStaysUsable(t *testing.T) {
	if provider.FakesDir() == "" {
		t.Skip("the silent provider is a fake CLI; set CROWBAR_FLOWS_FAKES")
	}
	script, err := filepath.Abs(filepath.Join(providerScripts, "hang.yaml"))
	require.NoError(t, err)
	rig := startRig(t, storm.Config{Provider: script})
	ctx, cancel := context.WithTimeout(context.Background(), faultDeadline)
	defer cancel()
	world := seeded(ctx, t, rig)
	prompt := func() client.Response {
		return call(ctx, t, rig, "home.thread.prompt", map[string]any{
			"projectId": world.SpaceID, "id": world.ThreadID, "text": "anyone there?", "clientRequestId": uuid.NewString(),
		})
	}
	require.Equal(t, http.StatusOK, prompt().Status)

	started := time.Now()
	stopped := call(ctx, t, rig, "home.thread.stop", map[string]any{"projectId": world.SpaceID, "id": world.ThreadID})

	require.Equal(t, http.StatusNoContent, stopped.Status)
	require.Less(t, time.Since(started), stopDeadline, "Stop is bounded")
	require.Equal(t, http.StatusOK, prompt().Status, "the thread takes another prompt after the stop")
	require.NoError(t, rig.Healthy(ctx))
}

func TestDiskFullFailsEachWriteVisiblyAndNothingIsHalfStored(t *testing.T) {
	dir := workdir(t)
	release, err := storm.MountDiskFull(context.Background(), dir)
	if err != nil {
		require.ErrorIs(t, err, mount.ErrMountDenied)
		t.Skipf("mounting is not permitted here: %v", err)
	}
	t.Cleanup(func() { require.NoError(t, release(context.Background())) })
	rig := startRig(t, storm.Config{Workdir: dir})
	ctx, cancel := context.WithTimeout(context.Background(), faultDeadline)
	defer cancel()
	world := seeded(ctx, t, rig)
	created := func(
		name string,
	) (
		client.Response,
		int,
	) {
		spaceDir, dirErr := spaceDir(t)
		require.NoError(t, dirErr)
		answer := call(ctx, t, rig, "space.create", map[string]any{"name": name, "path": spaceDir})
		listed := call(ctx, t, rig, "space.list", nil)
		count, namedErr := storm.Named(listed.Body, name)
		require.NoError(t, namedErr)
		return answer, count
	}
	free, err := storm.FillDisk(dir)
	require.NoError(t, err)

	renamed := call(ctx, t, rig, "space.update", map[string]any{"projectId": world.SpaceID, "name": "while-full"})
	answer, count := created("created-while-full")

	require.GreaterOrEqual(t, answer.Status, http.StatusBadRequest, "a create while full fails visibly: %s", answer.Body)
	require.GreaterOrEqual(t, renamed.Status, http.StatusBadRequest, "an update while full fails visibly: %s", renamed.Body)
	require.Zero(t, count, "a refused create leaves nothing stored")
	require.Zero(t, namedCount(t, call(ctx, t, rig, "space.list", nil), "while-full"), "a refused update leaves the name unchanged")
	require.NoError(t, rig.Healthy(ctx))

	require.NoError(t, free())
	freed := call(ctx, t, rig, "space.update", map[string]any{"projectId": world.SpaceID, "name": "after-free"})
	require.Less(t, freed.Status, 300, "writes work again once space is freed: %s", freed.Body)
	_, count = created("created-after-free")
	require.Equal(t, 1, count)
}

func TestSlowFileSystemStillGivesOneEffectPerKey(t *testing.T) {
	dir := workdir(t)
	release, err := storm.MountSlow(context.Background(), dir)
	if err != nil {
		require.ErrorIs(t, err, slowfs.ErrFuseUnavailable)
		t.Skipf("FUSE is not available here: %v", err)
	}
	t.Cleanup(func() { require.NoError(t, os.RemoveAll(dir+".backing")) })
	t.Cleanup(func() { require.NoError(t, release(context.Background())) })
	rig := startRig(t, storm.Config{Workdir: dir})
	ctx, cancel := context.WithTimeout(context.Background(), faultDeadline)
	defer cancel()
	cases := storm.Cases()
	for _, action := range []string{"space.update", "home.folder.create", "home.thread.rename", "home.thread.create"} {
		t.Run(action, func(t *testing.T) {
			route := storm.Route{Action: action}
			require.NoError(t, storm.Storm(ctx, envOver(t, rig), route, cases[action]))
		})
	}
}

func createThenPrompt(
	ctx context.Context,
	rig *storm.Rig,
	space string,
	id string,
	text string,
) (
	answer client.Response,
	err error,
) {
	created, err := attempt(ctx, rig, "home.thread.create", map[string]any{
		"projectId": space, "id": id, "provider": "claude",
	})
	if err != nil || created.Status != http.StatusCreated {
		return created, err
	}
	return attempt(ctx, rig, "home.thread.prompt", map[string]any{
		"projectId": space, "id": id, "text": text, "clientRequestId": uuid.NewString(),
	})
}

func titledWithoutWorking(
	ctx context.Context,
	rig *storm.Rig,
	space string,
	id string,
	title string,
) bool {
	got, err := attempt(ctx, rig, "home.thread.get", map[string]any{"projectId": space, "id": id})
	if err != nil {
		return false
	}
	var state struct {
		Working bool   `json:"working"`
		Title   string `json:"title"`
	}
	return got.Data(&state) == nil && !state.Working && state.Title == title
}

func TestPromptRightAfterCreateIsDeliveredOrRefusedUnderConcurrency(t *testing.T) {
	if provider.FakesDir() == "" {
		t.Skip("a live runner needs the fake provider CLIs; set CROWBAR_FLOWS_FAKES")
	}
	script, err := filepath.Abs(filepath.Join(providerScripts, "claude-echo.yaml"))
	require.NoError(t, err)
	rig := startRig(t, storm.Config{Provider: script})
	ctx, cancel := context.WithTimeout(context.Background(), faultDeadline)
	defer cancel()
	world := seeded(ctx, t, rig)
	const threads = 12
	const text = "count to ten"
	answers := make([]client.Response, threads)
	failures := make([]error, threads)
	ids := make([]string, threads)
	var group sync.WaitGroup
	for i := range threads {
		ids[i] = uuid.NewString()
		group.Add(1)
		go func() {
			defer group.Done()
			answers[i], failures[i] = createThenPrompt(ctx, rig, world.SpaceID, ids[i], text)
		}()
	}
	group.Wait()

	accepted := 0
	for i := range ids {
		require.NoError(t, failures[i], "thread %d got no answer", i)
		if answers[i].Status == http.StatusOK {
			accepted++
			continue
		}
		require.GreaterOrEqual(t, answers[i].Status, http.StatusBadRequest, "thread %d was neither accepted nor refused", i)
	}
	require.Positive(t, accepted, "every create or prompt was refused")
	for i, id := range ids {
		if answers[i].Status != http.StatusOK {
			continue
		}
		require.Eventually(t, func() bool {
			return titledWithoutWorking(ctx, rig, world.SpaceID, id, text)
		}, hangRecovery, hangPoll, "an accepted prompt of thread %s never started a turn", id)
	}
	require.NoError(t, rig.Healthy(ctx))
}
