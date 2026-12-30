package registry_test

import (
	"context"
	"errors"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/extension/bundle"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	gitID      = extension.ID("git")
	capWrite   = registry.Capability("fs:read-write")
	capMCP     = registry.Capability("mcp")
	baseMCP    = "  - mcp\n"
	baseSchema = `{"type":"object"}`
	fixture    = "internal/manifest/testdata/git.yaml"
	approved   = "approved"
)

var errRead = errors.New("read failed")

func stamp() time.Time {
	return time.Date(2026, 12, 8, 9, 0, 0, 0, time.UTC)
}

type shelf struct {
	refuse error
	items  map[extension.ID]registry.Book
}

func newShelf() *shelf {
	return &shelf{items: map[extension.ID]registry.Book{}}
}

func (s *shelf) FindByKey(
	_ context.Context,
	id extension.ID,
) (
	*registry.Book,
	error,
) {
	item, ok := s.items[id]
	if !ok {
		return nil, nil
	}
	item.Grants = slices.Clone(item.Grants)
	return &item, nil
}

func (s *shelf) Save(
	_ context.Context,
	item registry.Book,
) error {
	s.items[item.Extension] = item
	return nil
}

func (s *shelf) Delete(
	_ context.Context,
	id extension.ID,
) error {
	delete(s.items, id)
	return nil
}

func (s *shelf) Atomically(
	_ context.Context,
	fn func(tx store.Tx[registry.Book, extension.ID]) error,
) error {
	if refused := s.refuse; refused != nil {
		s.refuse = nil
		return refused
	}
	snapshot := maps.Clone(s.items)
	if err := fn(shelfTx{shelf: s}); err != nil {
		s.items = snapshot
		return err
	}
	return nil
}

type shelfTx struct {
	*shelf
}

func (shelfTx) Native() any { return nil }

func (t shelfTx) FindAll(
	_ context.Context,
) (
	[]registry.Book,
	error,
) {
	return slices.Collect(maps.Values(t.items)), nil
}

type pack struct {
	manifests map[string][]byte
	version   string
	err       error
}

func (p *pack) Manifest(
	_ extension.ID,
) (
	[]byte,
	error,
) {
	return p.manifests[p.version], p.err
}

func (p *pack) File(
	_ extension.ID,
	_ string,
) (
	[]byte,
	error,
) {
	return []byte(baseSchema), p.err
}

type enrolment struct {
	records   *backend
	books     *shelf
	pack      *pack
	registry  registry.Registry
	member    bundle.Entry
	activated []string
}

func gitManifest(
	t *testing.T,
	version string,
	mutate func(text string) string,
) []byte {
	t.Helper()
	raw, err := os.ReadFile(fixture)
	require.NoError(t, err)
	text := strings.Replace(string(raw), "version: 1.0.0\n", "version: "+version+"\n", 1)
	return []byte(mutate(text))
}

func newEnrolment(t *testing.T) (e *enrolment) {
	t.Helper()
	withoutMCP := func(text string) string { return strings.Replace(text, baseMCP, "", 1) }
	keep := func(text string) string { return text }
	e = &enrolment{records: newBackend(), books: newShelf(), member: bundle.Entry{ID: gitID, OnAtStart: true}}
	e.pack = &pack{manifests: map[string][]byte{
		"1.0.0": gitManifest(t, "1.0.0", withoutMCP),
		"1.1.0": gitManifest(t, "1.1.0", keep),
	}}
	e.boot()
	return e
}

func (e *enrolment) boot() {
	e.registry = registry.New(e.records, e.books, e.records)
}

func (e *enrolment) enroll(
	version string,
) error {
	e.pack.version = version
	enroller := registry.NewEnroll(e.registry, registry.NewReader(e.pack).Read, e.activate, stamp, retiresNothing)
	unpacked := unpack.Result{ID: gitID, Version: version, Digest: "d-" + version}
	if err := enroller.Enroll(context.Background(), unpacked, e.member); err != nil {
		return err
	}
	return e.load(unpacked)
}

func (e *enrolment) activate(
	_ extension.ID,
	version string,
) error {
	e.activated = append(e.activated, version)
	return nil
}

func (e *enrolment) current() string {
	if len(e.activated) == 0 {
		return ""
	}
	return e.activated[len(e.activated)-1]
}

func retiresNothing(
	context.Context,
	*registry.Record,
	registry.Offer,
) error {
	return nil
}

func (e *enrolment) load(
	unpacked unpack.Result,
) error {
	ctx := context.Background()
	offer, _, _, err := registry.NewReader(e.pack).Read(unpacked)
	if err != nil {
		return err
	}
	if err = e.registry.Installing.Declare(ctx, offer); err != nil {
		return err
	}
	held, err := e.registry.Records.Find(ctx, unpacked.ID)
	if err != nil || !held.Live() {
		return err
	}
	return e.registry.Powering.Enable(ctx, unpacked.ID)
}

func (e *enrolment) state(
	t *testing.T,
	capability registry.Capability,
) string {
	t.Helper()
	listed, err := e.registry.Approvals.Grants().List(context.Background(), gitID)
	require.NoError(t, err)
	index := slices.IndexFunc(listed, func(item registry.Grant) bool { return item.Capability == capability })
	if index < 0 {
		return ""
	}
	return string(listed[index].State)
}

func TestEnroll_FirstRun(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)

	require.NoError(t, e.enroll("1.0.0"))

	got, err := e.registry.Records.Find(ctx, gitID)
	require.NoError(t, err)
	require.Equal(t, registry.Release{Version: "1.0.0", Digest: "d-1.0.0"}, got.Current)
	assert.Equal(t, approved, e.state(t, capWrite))
	assert.Empty(t, e.state(t, capMCP))
	listed, err := e.registry.Approvals.Grants().List(ctx, gitID)
	require.NoError(t, err)
	for _, item := range listed {
		assert.Equal(t, registry.Decision{Client: "engine", At: stamp()}, item.Decision)
	}
	require.NoError(t, e.registry.Approvals.Grants().Check(ctx, gitID, registry.ProcessCapability("gh")))
}

func TestEnroll_InstallIDSurvivesAnUpdate(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	first, err := e.registry.Records.Find(ctx, gitID)
	require.NoError(t, err)
	require.NotEmpty(t, first.InstallID)
	e.boot()

	require.NoError(t, e.enroll("1.1.0"))

	second, err := e.registry.Records.Find(ctx, gitID)
	require.NoError(t, err)
	assert.Equal(t, first.InstallID, second.InstallID)
}

func TestEnroll_PackageUnreadable(t *testing.T) {
	e := newEnrolment(t)
	e.pack.err = errRead

	require.ErrorIs(t, e.enroll("1.0.0"), errRead)

	got, err := e.registry.Records.Find(context.Background(), gitID)
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestEnroll_ManifestRejected(t *testing.T) {
	e := newEnrolment(t)
	e.pack.manifests["1.0.0"] = []byte("manifest: 1\nid: git\n")

	require.Error(t, e.enroll("1.0.0"))

	got, err := e.registry.Records.Find(context.Background(), gitID)
	require.NoError(t, err)
	require.Nil(t, got)
}

func TestEnroll_LaterRun(t *testing.T) {
	tests := []struct {
		name        string
		prepare     func(t *testing.T, e *enrolment)
		wantEnabled bool
		wantWrite   string
	}{
		{name: "on stays on and the update approves what it adds", prepare: leaveOn, wantEnabled: true, wantWrite: approved},
		{name: "off stays off and the update still approves what it adds", prepare: turnOff, wantWrite: approved},
		{name: "a revoked grant stays revoked", prepare: revokeWrite, wantEnabled: true, wantWrite: "revoked"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnrolment(t)
			require.NoError(t, e.enroll("1.0.0"))
			tt.prepare(t, e)
			e.boot()

			require.NoError(t, e.enroll("1.1.0"))

			got, err := e.registry.Records.Find(context.Background(), gitID)
			require.NoError(t, err)
			require.Equal(t, registry.Release{Version: "1.1.0", Digest: "d-1.1.0"}, got.Current)
			require.Equal(t, &registry.Release{Version: "1.0.0", Digest: "d-1.0.0"}, got.Previous)
			assert.Equal(t, tt.wantEnabled, len(e.registry.Cataloguing.Tools(gitID)) > 0)
			assert.Equal(t, tt.wantWrite, e.state(t, capWrite))
			assert.Equal(t, approved, e.state(t, capMCP))
		})
	}
}

func leaveOn(
	*testing.T,
	*enrolment,
) {
}

func turnOff(
	t *testing.T,
	e *enrolment,
) {
	t.Helper()
	require.NoError(t, e.registry.Powering.Disable(context.Background(), gitID))
}

func revokeWrite(
	t *testing.T,
	e *enrolment,
) {
	t.Helper()
	require.NoError(t, e.registry.Approvals.Grants().Revoke(context.Background(), "git:"+string(capWrite), registry.Decision{}))
}

func TestEnroll_SameVersionChangesNothing(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	e.boot()

	require.NoError(t, e.enroll("1.0.0"))

	got, err := e.registry.Records.Find(context.Background(), gitID)
	require.NoError(t, err)
	require.Nil(t, got.Previous)
	require.Empty(t, e.state(t, capMCP))
}

func TestEnroll_OlderEngineRunsItsOwnGit(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.1.0"))
	e.boot()

	require.NoError(t, e.enroll("1.0.0"))

	got, err := e.registry.Records.Find(context.Background(), gitID)
	require.NoError(t, err)
	require.Equal(t, registry.Release{Version: "1.0.0", Digest: "d-1.0.0"}, got.Current)
}

func TestEnroll_StorageVersion(t *testing.T) {
	tests := []struct {
		name       string
		stored     int
		wantEnable bool
		wantReason string
	}{
		{name: "stored equal to bundled runs", stored: 1, wantEnable: true},
		{name: "stored newer than bundled needs a newer Crowbar", stored: 2, wantReason: "needs a newer Crowbar"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := newEnrolment(t)
			require.NoError(t, e.enroll("1.0.0"))
			held := e.records.rows[gitID]
			held.StorageVersion = tt.stored
			e.records.rows[gitID] = held
			e.boot()

			require.NoError(t, e.enroll("1.1.0"))

			got, err := e.registry.Records.Find(context.Background(), gitID)
			require.NoError(t, err)
			require.Equal(t, tt.wantReason, got.Reason)
			require.Equal(t, tt.wantEnable, len(e.registry.Cataloguing.Tools(gitID)) > 0)
		})
	}
}

func TestEnroll_FirstRunRecordsTheStorageVersion(t *testing.T) {
	e := newEnrolment(t)

	require.NoError(t, e.enroll("1.0.0"))

	got, err := e.registry.Records.Find(context.Background(), gitID)
	require.NoError(t, err)
	require.Zero(t, got.StorageVersion)
}

func TestEnroll_AnUpdateCutShortBeforeItsGrantsIsFinishedByTheNextStart(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	require.Empty(t, e.state(t, capMCP))
	died := errors.New("died before the grants were accepted")
	e.books.refuse = died
	e.boot()
	require.ErrorIs(t, e.enroll("1.1.0"), died)
	e.boot()

	require.NoError(t, e.enroll("1.1.0"))

	assert.Equal(t, approved, e.state(t, capMCP))
}

type offCase struct {
	name        string
	before      func(t *testing.T, e *enrolment)
	version     string
	wantCurrent string
	wantStaged  string
	wantEnabled bool
	wantWrite   string
	wantMCP     string
}

func offFromStart(
	t *testing.T,
) (
	e *enrolment,
) {
	t.Helper()
	e = newEnrolment(t)
	e.member.OnAtStart = false
	return e
}

func agreed(
	t *testing.T,
	e *enrolment,
) {
	t.Helper()
	ctx := context.Background()
	_, err := e.registry.Approvals.Grants().TurnOn(ctx, nil, registry.Turn{Extension: gitID, Decision: registry.Decision{Client: "desktop"}})
	require.NoError(t, err)
	require.NoError(t, e.registry.Powering.Enable(ctx, gitID))
}

func untouched(
	*testing.T,
	*enrolment,
) {
}

func TestEnroll_OffFromStart(t *testing.T) {
	tests := []offCase{
		{name: "it is recorded off with nothing approved", version: "1.0.0", wantCurrent: "1.0.0", wantWrite: "needs-approval"},
		{name: "an update that asks for more waits, although nothing was agreed to yet", before: untouched, version: "1.1.0", wantCurrent: "1.0.0", wantStaged: "1.1.0", wantWrite: "needs-approval"},
		{name: "an update that asks for more waits while the agreed version stays on", before: agreed, version: "1.1.0", wantCurrent: "1.0.0", wantStaged: "1.1.0", wantEnabled: true, wantWrite: approved},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt offCase) run(
	t *testing.T,
) {
	e := offFromStart(t)
	if tt.before != nil {
		require.NoError(t, e.enroll("1.0.0"))
		tt.before(t, e)
		e.boot()
	}

	require.NoError(t, e.enroll(tt.version))

	got, err := e.registry.Records.Find(context.Background(), gitID)
	require.NoError(t, err)
	assert.True(t, got.Bundled)
	assert.Equal(t, tt.wantCurrent, got.Current.Version.String())
	assert.Equal(t, tt.wantCurrent, e.current())
	assert.Equal(t, tt.wantStaged, stagedVersion(got))
	assert.Equal(t, tt.wantEnabled, got.Live())
	assert.Equal(t, tt.wantWrite, e.state(t, capWrite))
	assert.Equal(t, tt.wantMCP, e.state(t, capMCP))
}

func stagedVersion(
	held *registry.Record,
) string {
	if held.Staged == nil {
		return ""
	}
	return held.Staged.Version.String()
}

func TestEnroll_OffFromStartMovesOnWhenNothingMoreIsAsked(t *testing.T) {
	e := offFromStart(t)
	e.pack.manifests["1.0.0"] = e.pack.manifests["1.1.0"]
	require.NoError(t, e.enroll("1.0.0"))
	e.boot()

	require.NoError(t, e.enroll("1.1.0"))

	got, err := e.registry.Records.Find(context.Background(), gitID)
	require.NoError(t, err)
	assert.Equal(t, "1.1.0", got.Current.Version.String())
	assert.Equal(t, "1.1.0", e.current())
	assert.Nil(t, got.Staged)
	assert.False(t, got.Live())
	assert.Equal(t, "needs-approval", e.state(t, capMCP))
}

func TestEnroll_AWaitingUpdateNoLongerCarriedIsDropped(t *testing.T) {
	e := offFromStart(t)
	require.NoError(t, e.enroll("1.0.0"))
	e.boot()
	require.NoError(t, e.enroll("1.1.0"))
	e.boot()

	require.NoError(t, e.enroll("1.0.0"))

	got, err := e.registry.Records.Find(context.Background(), gitID)
	require.NoError(t, err)
	assert.Nil(t, got.Staged)
	assert.Equal(t, "1.0.0", e.current())
}

func TestEnroll_AnInstallThatDidNotComeWithCrowbarKeepsNoApprovals(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	held := e.records.rows[gitID]
	held.Bundled = false
	e.records.rows[gitID] = held
	e.member.OnAtStart = false
	e.boot()

	require.NoError(t, e.enroll("1.1.0"))

	got, err := e.registry.Records.Find(ctx, gitID)
	require.NoError(t, err)
	assert.True(t, got.Bundled)
	assert.False(t, got.Live())
	assert.Equal(t, "needs-approval", e.state(t, capWrite))
}
