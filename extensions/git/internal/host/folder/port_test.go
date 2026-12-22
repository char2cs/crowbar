package folder_test

import (
	"bytes"
	"reflect"
	"testing"

	hostfolderspec "github.com/char2cs/crowbar/extensions/git/internal/host/folder/spec"
	style "github.com/char2cs/crowbar/extensions/git/internal/host/folder/style"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
	domainfolder "github.com/char2cs/crowbar/extensions/git/internal/fake/folder"
	folderfake "github.com/char2cs/crowbar/extensions/git/internal/fake/host/folder"
	"github.com/char2cs/crowbar/extensions/git/internal/guest/problem"
	"github.com/char2cs/crowbar/extensions/git/internal/host/folder"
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
	reader, writer, _, _ := folderfake.NewPort(t.TempDir())
	if c.seed {
		_, err := writer.Upsert(repoSpec("s1", "repo:/a"), nil)
		requireNoError(t, err)
	}
	listed, err := writer.Upsert(repoSpec("s1", "repo:/a"), c.expected)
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
	reader, writer, reviser, host = folderfake.NewPort(t.TempDir())
	_, err := writer.Upsert(repoSpec("s1", "repo:/a"), nil)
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
	reader, _, _, host := folderfake.NewPort(t.TempDir())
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
	_, writer, _, host := folderfake.NewPort(t.TempDir())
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
	space string,
	key string,
) hostfolderspec.Spec {
	return hostfolderspec.Spec{
		SpaceID: space,
		Key:     key,
		Style:   style.Style{Font: style.FontText, Label: key, TitleFrom: style.TitleFromLabel},
		State:   hostfolderspec.State{Phase: hostfolderspec.PhaseReady},
	}
}

func text(value string) *string {
	return &value
}
