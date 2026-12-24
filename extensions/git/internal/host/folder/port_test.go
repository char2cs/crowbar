package folder_test

import (
	"bytes"
	"reflect"
	"testing"

	"go.bytecodealliance.org/cm"

	witfolders "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/folders"
	"github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/types"

	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
	hostfolderspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"
	"github.com/char2cs/crowbar/extensions/git/tests/fake"
	"github.com/char2cs/crowbar/extensions/git/tests/fake/fault"
	domainfolder "github.com/char2cs/crowbar/extensions/git/tests/fake/folder"
)

func failureOf(
	t *testing.T,
	err error,
) problem.Error {
	t.Helper()
	if err == nil {
		t.Fatal("want an error, got nil")
	}
	return problem.AsError(err)
}

func requireKind(
	t *testing.T,
	err error,
	want problem.ErrorKind,
) {
	t.Helper()
	if got := failureOf(t, err).Kind; got != want {
		t.Fatalf("kind = %s, want %s (%v)", got, want, err)
	}
}

type upsertCase struct {
	name     string
	seed     bool
	expected *uint64
	wantRev  uint64
	conflict uint64
}

func (c upsertCase) run(t *testing.T) {
	reader, writer, _, _ := fake.NewFolderPort(t.TempDir())
	if c.seed {
		_, err := writer.Upsert(repoSpec("repo:/a"), nil)
		requireNoError(t, err)
	}
	listed, err := writer.Upsert(repoSpec("repo:/a"), c.expected)
	if c.conflict != 0 {
		requireRevision(t, err, c.conflict)
		return
	}
	requireNoError(t, err)
	requireStored(t, reader, listed, c.wantRev)
}

func requireRevision(
	t *testing.T,
	err error,
	want uint64,
) {
	t.Helper()
	if got := failureOf(t, err).Revision; got != want {
		t.Fatalf("revision = %d, want %d", got, want)
	}
}

func requireStored(
	t *testing.T,
	reader folder.Reader,
	stored hostfolderspec.Folder,
	wantRev uint64,
) {
	t.Helper()
	if stored.Rev != wantRev || stored.ID == "" {
		t.Fatalf("folder = %+v, want rev %d with an id", stored, wantRev)
	}
	listed, err := reader.List("s1")
	requireNoError(t, err)
	if len(listed) != 1 || listed[0].Rev != wantRev {
		t.Fatalf("listed = %+v", listed)
	}
}

func TestUpsertThenListRoundTrips(t *testing.T) {
	cases := []upsertCase{
		{name: "creates", wantRev: 1},
		{name: "updates at the current revision", seed: true, expected: revision(1), wantRev: 2},
		{name: "conflicts on a stale revision", seed: true, expected: revision(7), conflict: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

type keyedCase struct {
	name string
	key  string
	want problem.ErrorKind
}

func seededPort(t *testing.T) (
	reader folder.Reader,
	writer folder.Writer,
	reviser folder.Reviser,
	host *fake.Host,
) {
	t.Helper()
	reader, writer, reviser, host = fake.NewFolderPort(t.TempDir())
	_, err := writer.Upsert(repoSpec("repo:/a"), nil)
	requireNoError(t, err)
	return reader, writer, reviser, host
}

func (c keyedCase) runRemove(t *testing.T) {
	reader, writer, _, _ := seededPort(t)
	err := writer.Remove("s1", c.key)
	if c.want != "" {
		requireKind(t, err, c.want)
		return
	}
	requireNoError(t, err)
	listed, err := reader.List("s1")
	requireNoError(t, err)
	if len(listed) != 0 {
		t.Fatalf("listed = %+v", listed)
	}
}

func (c keyedCase) runIgnore(t *testing.T) {
	_, _, reviser, host := seededPort(t)
	err := reviser.SetIgnorePatterns("s1", c.key, []string{"build/", "*.log"})
	if c.want != "" {
		requireKind(t, err, c.want)
		return
	}
	requireNoError(t, err)
	got := host.Folders.IgnorePatterns("s1", c.key)
	if len(got) != 2 || got[0] != "build/" {
		t.Fatalf("patterns = %v", got)
	}
}

func keyedCases() []keyedCase {
	return []keyedCase{
		{name: "known key", key: "repo:/a"},
		{name: "unknown key", key: "repo:/b", want: problem.KindNotFound},
	}
}

func TestRemoveDeletesAndRefusesUnknownKeys(t *testing.T) {
	for _, tc := range keyedCases() {
		t.Run(tc.name, tc.runRemove)
	}
}

func TestSetIgnorePatterns(t *testing.T) {
	for _, tc := range keyedCases() {
		t.Run(tc.name, tc.runIgnore)
	}
}

func TestAllocatePathRecordsTheHint(t *testing.T) {
	reader, _, _, host := fake.NewFolderPort(t.TempDir())
	first, err := reader.AllocatePath("s1", "repo")
	requireNoError(t, err)
	second, err := reader.AllocatePath("s1", "repo")
	requireNoError(t, err)
	recorded := host.Folders.Allocations()
	want := []domainfolder.Allocation{
		{SpaceID: "s1", Hint: "repo", Path: first},
		{SpaceID: "s1", Hint: "repo", Path: second},
	}
	if first == second || !reflect.DeepEqual(recorded, want) {
		t.Fatalf("paths %q %q recorded %+v", first, second, recorded)
	}
}

func TestPutIconStoresTheImage(t *testing.T) {
	_, writer, _, host := fake.NewFolderPort(t.TempDir())
	image := []byte{1, 2, 3}
	reference, err := writer.PutIcon(image)
	requireNoError(t, err)
	stored, found := host.Folders.Icon(reference)
	if !found || !bytes.Equal(stored, image) {
		t.Fatalf("icon %q = %v, found %v", reference, stored, found)
	}
}

func revision(value uint64) *uint64 {
	return &value
}

func requireNoError(
	t *testing.T,
	err error,
) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func repoSpec(
	key string,
) hostfolderspec.Spec {
	return hostfolderspec.Spec{
		SpaceID: "s1",
		Key:     key,
		Style:   style.Style{Font: style.FontText, Label: key, TitleFrom: style.TitleFromLabel},
		State:   hostfolderspec.State{Phase: hostfolderspec.PhaseReady},
	}
}

func text(value string) *string {
	return &value
}

type observed struct {
	folders []hostfolderspec.Folder
}

func (o *observed) Written(written hostfolderspec.Folder) {
	o.folders = append(o.folders, written)
}

type observeCase struct {
	name    string
	write   func(writer folder.Writer, reviser folder.Reviser) error
	refused bool
}

func (c observeCase) run(t *testing.T) {
	host := fake.NewHost(t.TempDir())
	_, err := host.Folders.Upsert(domainfolder.Spec{SpaceID: "s1", Key: "repo:/a"}, nil)
	requireNoError(t, err)
	seen := &observed{}
	_, writer, reviser := folder.New(domainfolder.Table(host.Folders), seen)
	err = c.write(writer, reviser)
	if c.refused {
		refusedSilently := err != nil && len(seen.folders) == 0
		if !refusedSilently {
			t.Fatalf("err = %v, observed = %+v", err, seen.folders)
		}
		return
	}
	requireNoError(t, err)
	stored, _ := host.Folders.Find("s1", "repo:/a")
	got := []any{len(seen.folders), seen.folders[0].Rev, seen.folders[0].ID}
	if !reflect.DeepEqual(got, []any{1, stored.Rev, stored.ID}) {
		t.Fatalf("observed = %+v, stored = %+v", seen.folders, stored)
	}
}

func TestWritesReachTheObserverOnce(t *testing.T) {
	cases := []observeCase{
		{name: "upsert", write: func(
			writer folder.Writer,
			_ folder.Reviser,
		) error {
			_, err := writer.Upsert(repoSpec("repo:/a"), nil)
			return err
		}},
		{name: "set state", write: func(
			_ folder.Writer,
			reviser folder.Reviser,
		) error {
			return reviser.SetState("s1", "repo:/a", hostfolderspec.State{Phase: hostfolderspec.PhaseBusy})
		}},
		{name: "move", write: func(
			_ folder.Writer,
			reviser folder.Reviser,
		) error {
			return reviser.Move("s1", "repo:/a", "user:1")
		}},
		{name: "refused upsert", refused: true, write: func(
			writer folder.Writer,
			_ folder.Reviser,
		) error {
			_, err := writer.Upsert(repoSpec("repo:/a"), revision(7))
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func TestSetStateRewritesOnlyTheState(t *testing.T) {
	_, writer, reviser, host := fake.NewFolderPort(t.TempDir())
	_, err := writer.Upsert(repoSpec("wt:/b"), nil)
	requireNoError(t, err)
	requireNoError(t, reviser.SetState("s1", "wt:/b", hostfolderspec.State{Phase: hostfolderspec.PhaseBusy, Detail: "Merging"}))
	stored, _ := host.Folders.Find("s1", "wt:/b")
	want := domainfolder.State{Phase: domainfolder.PhaseBusy, Detail: "Merging"}
	if stored.Spec.State != want || stored.Rev != 2 {
		t.Fatalf("stored = %+v", stored)
	}
	if stored.Spec.Style.Label != "wt:/b" {
		t.Fatalf("style = %+v", stored.Spec.Style)
	}
}

func TestMoveRewritesOnlyTheParent(t *testing.T) {
	_, writer, reviser, host := fake.NewFolderPort(t.TempDir())
	_, err := writer.Upsert(repoSpec("wt:/b"), nil)
	requireNoError(t, err)
	requireNoError(t, reviser.Move("s1", "wt:/b", "repo:/a"))
	stored, _ := host.Folders.Find("s1", "wt:/b")
	if !reflect.DeepEqual(stored.Spec.Parent, text("repo:/a")) || stored.Rev != 2 {
		t.Fatalf("stored = %+v", stored)
	}
}

type reviseCase struct {
	name   string
	revise func(reviser folder.Reviser) error
}

type contention struct {
	host    *fake.Host
	rival   domainfolder.Spec
	wins    int
	tries   int
	failure error
}

func (c *contention) reviser(t *testing.T) folder.Reviser {
	t.Helper()
	c.host = fake.NewHost(t.TempDir())
	_, err := c.host.Folders.Upsert(domainfolder.Spec{SpaceID: "s1", Key: "wt:/b"}, nil)
	requireNoError(t, err)
	imports := domainfolder.Table(c.host.Folders)
	list := imports.List
	imports.List = func(spaceID string) cm.Result[witfolders.ErrorShape, cm.List[types.Folder], types.Error] {
		listed := list(spaceID)
		c.tries++
		if c.tries <= c.wins {
			_, err := c.host.Folders.Upsert(c.rival, nil)
			requireNoError(t, err)
		}
		return listed
	}
	_, _, reviser := folder.New(imports, &observed{})
	return reviser
}

type survivalCase struct {
	name   string
	rival  domainfolder.Spec
	revise func(reviser folder.Reviser) error
	want   domainfolder.Spec
}

func (c survivalCase) run(t *testing.T) {
	contended := &contention{rival: c.rival, wins: 1}
	requireNoError(t, c.revise(contended.reviser(t)))
	stored, _ := contended.host.Folders.Find("s1", "wt:/b")
	got := []any{stored.Spec.Parent, stored.Spec.State, contended.tries}
	if !reflect.DeepEqual(got, []any{c.want.Parent, c.want.State, 2}) {
		t.Fatalf("stored = %+v after %d tries, want %+v", stored.Spec, contended.tries, c.want)
	}
}

func TestRevisionsReapplyOnTheFreshRowAfterAConflict(t *testing.T) {
	moved := domainfolder.Spec{SpaceID: "s1", Key: "wt:/b", Parent: text("user:1")}
	busy := domainfolder.Spec{SpaceID: "s1", Key: "wt:/b", State: domainfolder.State{Phase: domainfolder.PhaseBusy, Detail: "Moving"}}
	ready := domainfolder.State{Phase: domainfolder.PhaseReady}
	cases := []survivalCase{
		{
			name:  "set state keeps the new parent",
			rival: moved,
			revise: func(reviser folder.Reviser) error {
				return reviser.SetState("s1", "wt:/b", hostfolderspec.State{Phase: hostfolderspec.PhaseReady})
			},
			want: domainfolder.Spec{SpaceID: "s1", Key: "wt:/b", Parent: text("user:1"), State: ready},
		},
		{
			name:  "move keeps the new state",
			rival: busy,
			revise: func(reviser folder.Reviser) error {
				return reviser.Move("s1", "wt:/b", "repo:/a")
			},
			want: domainfolder.Spec{SpaceID: "s1", Key: "wt:/b", Parent: text("repo:/a"), State: busy.State},
		},
		{
			name:  "relabel keeps the new state",
			rival: busy,
			revise: func(reviser folder.Reviser) error {
				return reviser.Relabel("s1", "wt:/b", "feat/new")
			},
			want: domainfolder.Spec{SpaceID: "s1", Key: "wt:/b", State: busy.State},
		},
		{
			name:  "move to the top level clears the parent",
			rival: moved,
			revise: func(reviser folder.Reviser) error {
				return reviser.Move("s1", "wt:/b", "")
			},
			want: domainfolder.Spec{SpaceID: "s1", Key: "wt:/b", State: ready},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}

func (c reviseCase) runConflict(t *testing.T) {
	contended := &contention{rival: domainfolder.Spec{SpaceID: "s1", Key: "wt:/b"}, wins: 100}
	requireRevision(t, c.revise(contended.reviser(t)), 9)
	if contended.tries != 8 {
		t.Fatalf("tries = %d, want 8", contended.tries)
	}
}

func (c reviseCase) runOtherFailure(t *testing.T) {
	contended := &contention{}
	reviser := contended.reviser(t)
	contended.host.Faults.Inject(fault.CallFoldersUpsert, fault.NewError(fault.KindUnavailable, "down"), 1)
	requireKind(t, c.revise(reviser), problem.KindUnavailable)
	if contended.tries != 1 {
		t.Fatalf("tries = %d, want 1", contended.tries)
	}
}

func (c reviseCase) runUnknownKey(t *testing.T) {
	_, _, reviser, _ := fake.NewFolderPort(t.TempDir())
	requireKind(t, c.revise(reviser), problem.KindNotFound)
}

func (c reviseCase) runListFailure(t *testing.T) {
	_, _, reviser, host := fake.NewFolderPort(t.TempDir())
	host.Faults.Inject(fault.CallFoldersList, fault.NewError(fault.KindUnavailable, "down"), 1)
	requireKind(t, c.revise(reviser), problem.KindUnavailable)
}

func TestRevisionsRefuse(t *testing.T) {
	cases := []reviseCase{
		{name: "set state", revise: func(reviser folder.Reviser) error {
			return reviser.SetState("s1", "wt:/b", hostfolderspec.State{Phase: hostfolderspec.PhaseReady})
		}},
		{name: "move", revise: func(reviser folder.Reviser) error {
			return reviser.Move("s1", "wt:/b", "repo:/a")
		}},
		{name: "relabel", revise: func(reviser folder.Reviser) error {
			return reviser.Relabel("s1", "wt:/b", "feat/new")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name+" gives up after eight conflicts", tc.runConflict)
		t.Run(tc.name+" does not retry another failure", tc.runOtherFailure)
		t.Run(tc.name+" refuses an unknown key", tc.runUnknownKey)
		t.Run(tc.name+" returns a list failure", tc.runListFailure)
	}
}
