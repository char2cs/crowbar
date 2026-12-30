package extension_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension/notice"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainhealth "github.com/char2cs/crowbar/api/internal/domain/extension/health"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
	witlog "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/log"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/app/flow/delivery"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	extensionuse "github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/ceiling"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

var (
	_ extensionlife.CommandPower   = extension.Extension{}.Power
	_ extensionlife.ReconcilePower = extension.Extension{}.Power
	_ extensionuse.Switcher        = extension.Extension{}.Power
)

func activationsIn(
	spaces ...string,
) (
	errands []courier.Errand,
) {
	for _, id := range spaces {
		errands = append(errands, courier.Errand{Extension: demoID, Event: "extension.activated", SpaceID: id})
	}
	return errands
}

func TestEnable(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"activates once per open space", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)
			r.ext.Space.SpaceOpened(spaceOne)
			r.ext.Space.SpaceOpened(spaceTwo)
			errands := extension.RecordErrands(t, r.ext)

			require.NoError(t, r.ext.Power.Enable(context.Background(), demoID, registry.Decision{Client: "local"}))

			require.ElementsMatch(t, activationsIn(spaceOne, spaceTwo), errands.Sent)
			require.Empty(t, r.guest.called("on-event"))
		}},
		{"waits for the first call when no space is open", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)

			require.NoError(t, r.ext.Power.Enable(context.Background(), demoID, registry.Decision{Client: "local"}))

			require.Empty(t, r.guest.called("on-event"))
			require.Equal(t, 1, r.guest.instances())
		}},
		{"is idempotent when already on", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)

			require.NoError(t, r.ext.Power.Enable(context.Background(), demoID, registry.Decision{Client: "local"}))
		}},
		{"refuses an extension that is not installed", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			require.ErrorIs(t, r.ext.Power.Enable(context.Background(), "absent", registry.Decision{Client: "local"}), fault.ErrNotFound)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}

func TestDisable(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"stops admitting calls", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			require.NoError(t, r.ext.Power.Disable(context.Background(), demoID))

			_, err := r.ext.Action.Action(context.Background(), demoID, "act", event.UserOrigin(), shape.CallContext{}, "{}")

			require.ErrorIs(t, err, fault.ErrUnavailable)
			require.ErrorContains(t, err, "demo is off")
		}},
		{"clears the ignore patterns of its folders", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)

			require.NoError(t, r.ext.Power.Disable(context.Background(), demoID))

			require.ElementsMatch(t, []ignoreCall{
				{space: spaceOne, key: "worktree-a"},
			}, r.ignore.calls)
		}},
		{"fails the parked calls of the extension as off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			waitID := r.ext.Wait.Pending(demoID, 1<<40, []byte(`{}`), "topic")

			require.NoError(t, r.ext.Power.Disable(context.Background(), demoID))

			require.ErrorIs(t, r.ext.Wait.Complete(demoID, waitID, []byte(`{}`)), fault.ErrInvalid)
		}},
		{"drops its tools", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			require.NoError(t, r.ext.Power.Disable(context.Background(), demoID))

			require.Empty(t, r.ext.Tool.Tools(demoID))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}

func TestRestart(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	r.ext.Power.Restart(demoID)

	status, err := r.ext.Registry.Status(demoID)
	require.NoError(t, err)
	require.Zero(t, status.Crashes)
}

func decision() registry.Decision {
	return registry.Decision{Client: "settings", At: time.Unix(1700000000, 0)}
}

func firstGrant(
	t *testing.T,
	r *rig,
) string {
	t.Helper()
	listed, err := r.ext.Grant.Grants(context.Background(), demoID)
	require.NoError(t, err)
	require.NotEmpty(t, listed)
	return listed[0].ID()
}

func TestGrants(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"lists what the package asks for", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)

			listed, err := r.ext.Grant.Grants(t.Context(), demoID)

			require.NoError(t, err)
			require.Len(t, listed, 1)
			require.Equal(t, "net:example.org", string(listed[0].Capability))
		}},
		{"refuses to approve a grant that does not exist", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)

			require.Error(t, r.ext.Grant.Approve(t.Context(), "demo:process:nothing", decision()))
		}},
		{"refuses to revoke a grant that does not exist", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)

			require.Error(t, r.ext.Grant.Revoke(t.Context(), "demo:process:nothing", decision()))
		}},
		{"drops the running instances of the extension when a grant is revoked", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			_, err := r.ext.Action.Action(t.Context(), demoID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")
			require.NoError(t, err)
			grantID := firstGrant(t, r)
			require.NoError(t, r.ext.Grant.Approve(t.Context(), grantID, decision()))

			require.NoError(t, r.ext.Grant.Revoke(t.Context(), grantID, decision()))

			_, err = r.ext.Action.Action(t.Context(), demoID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")
			require.NoError(t, err)
			require.Equal(t, 2, r.guest.instances())
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}

const (
	hostingRef = "crowbar:forge/hosting@1.0.0"
	absentRef  = "crowbar:review/threads@1.0.0"
	hostingUse = "use:crowbar:forge/hosting"
	absentUse  = "use:crowbar:review/threads"
)

func providerPackage(
	t *testing.T,
) (
	path string,
) {
	t.Helper()
	const document = "interfaces/hosting.json"
	body := []byte(`{"functions":[{"name":"pull-request-for"}],"events":[{"name":"forge.pr-changed","schema":{}}]}`)
	digest := sha256.Sum256(body)
	files := releaseFiles(demoVersion, identity)
	manifest := string(files["crowbar.extension.yaml"])
	manifest = strings.ReplaceAll(manifest, "demo", "forge")
	manifest = strings.Replace(manifest, "files:\n", "files:\n  "+document+": "+hex.EncodeToString(digest[:])+"\n", 1)
	manifest = strings.Replace(manifest, "storage-version: 1", "storage-version: 1\nprovides: ["+hostingRef+"]", 1)
	files["crowbar.extension.yaml"] = []byte(manifest)
	files[document] = body
	return zipped(t, "forge.crowbar-ext", files)
}

func using(
	manifest string,
) string {
	uses := "uses: [{ iface: " + hostingRef + " }, { iface: " + absentRef + " }]\n"
	return strings.Replace(manifest, "grants:\n", uses+"grants:\n", 1)
}

func states(
	t *testing.T,
	r *rig,
) (
	held map[registry.Capability]string,
) {
	t.Helper()
	listed, err := r.ext.Grant.Grants(t.Context(), demoID)
	require.NoError(t, err)
	held = map[registry.Capability]string{}
	for _, item := range listed {
		held[item.Capability] = string(item.State)
	}
	return held
}

type turnOnCase struct {
	name   string
	revoke string
	want   map[registry.Capability]string
}

func TestEnableApprovesWhatWasListed(t *testing.T) {
	tests := []turnOnCase{
		{name: "listed grants and a provided use", want: map[registry.Capability]string{
			"net:example.org": "approved",
			hostingUse:        "approved",
			absentUse:         "needs-approval",
		}},
		{name: "a revoked grant stays revoked", revoke: "demo:net:example.org", want: map[registry.Capability]string{
			"net:example.org": "revoked",
			hostingUse:        "approved",
			absentUse:         "needs-approval",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestEnableRecordsWhoApproved(t *testing.T) {
	r := newRig(t)
	_, _, err := r.ext.Package.Install(t.Context(), packageAt(t, demoVersion, using))
	require.NoError(t, err)

	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, decision()))

	listed, err := r.ext.Grant.Grants(t.Context(), demoID)
	require.NoError(t, err)
	approved := map[registry.Capability]string{}
	for _, item := range listed {
		approved[item.Capability] = item.Decision.Client
	}
	require.Equal(t, decision().Client, approved["net:example.org"])
}

func (c turnOnCase) check(t *testing.T) {
	r := newRig(t)
	_, _, err := r.ext.Package.Install(t.Context(), providerPackage(t))
	require.NoError(t, err)
	require.NoError(t, r.ext.Power.Enable(t.Context(), "forge", registry.Decision{Client: "local"}))
	_, _, err = r.ext.Package.Install(t.Context(), packageAt(t, demoVersion, using))
	require.NoError(t, err)
	c.revokeFirst(t, r)

	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))

	require.Equal(t, c.want, states(t, r))
}

func (c turnOnCase) revokeFirst(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	if c.revoke != "" {
		require.NoError(t, r.ext.Grant.Revoke(t.Context(), c.revoke, decision()))
	}
}

type factLog struct {
	facts []event.Fact
}

func (l *factLog) Emit(
	_ context.Context,
	_ any,
	fact event.Fact,
) error {
	l.facts = append(l.facts, fact)
	return nil
}

func (l *factLog) named(
	name event.Name,
) (
	held []event.Fact,
) {
	for _, fact := range l.facts {
		if fact.Name == name {
			held = append(held, fact)
		}
	}
	return held
}

type followers map[string]func(ctx context.Context, fact event.Fact) error

func (f followers) Follow(
	_ context.Context,
	subscriber string,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	f[subscriber] = handler
	return nil
}

type noFolders struct{}

func (noFolders) Folder(
	context.Context,
	string,
	string,
) (
	folder.Folder,
	bool,
	error,
) {
	return folder.Folder{}, false, nil
}

func (noFolders) FolderByPath(
	context.Context,
	string,
	string,
) (
	folder.Folder,
	bool,
	error,
) {
	return folder.Folder{}, false, nil
}

type noThreads struct{}

func (noThreads) Get(
	context.Context,
	thread.ID,
) (
	threadview.Info,
	error,
) {
	return threadview.Info{}, problem.ErrNotFound
}

func everyPath(
	string,
) (
	bool,
	error,
) {
	return true, nil
}

func TestAnApprovalReachesEveryOpenSpace(t *testing.T) {
	r := newRig(t)
	log := &factLog{}
	r.grants = log
	r.restart(t, nil)
	r.turnOn(t)
	r.ext.Space.SpaceOpened(spaceOne)
	r.ext.Space.SpaceOpened(spaceTwo)
	bus := followers{}
	relayed := struct {
		extension.Dispatch
		extension.Space
		extension.Grant
	}{r.ext.Dispatch, r.ext.Space, r.ext.Grant}
	require.NoError(t, delivery.NewRelay(bus, r.reg.Subscriptions, relayed, r.ports.Spaces, noFolders{}, noThreads{}, everyPath).Start(t.Context()))
	grantID := firstGrant(t, r)
	require.NoError(t, r.ext.Grant.Revoke(t.Context(), grantID, decision()))

	require.NoError(t, r.ext.Grant.Approve(t.Context(), grantID, decision()))
	granted := log.named(event.PermissionGranted)
	require.Len(t, granted, 1)
	require.NoError(t, bus["delivery/demo"](t.Context(), granted[0]))

	require.Equal(t, []announced{
		{event: granted[0].ID, name: grantedEvent, space: spaceOne, key: granted[0].ID + "/" + spaceOne},
		{event: granted[0].ID, name: grantedEvent, space: spaceTwo, key: granted[0].ID + "/" + spaceTwo},
	}, announcements(t, r.guest.called("on-event")))
}

func TestAdmits(t *testing.T) {
	tests := []struct {
		name  string
		event string
		want  bool
	}{
		{name: "an engine name", event: "folder.changed", want: true},
		{name: "its own name", event: "demo.changed", want: true},
		{name: "another extension's name", event: "forge.changed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)

			got, err := r.ext.Grant.Admits(t.Context(), demoID, tt.event)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

var _ extui.Bundles = extension.Extension{}.Decision

func TestBundlesOpen(t *testing.T) {
	r := newRig(t)
	r.install(t)

	file, err := r.ext.Decision.Open(demoID, "index.html")

	require.NoError(t, err)
	content, err := io.ReadAll(file)
	require.NoError(t, err)
	require.NoError(t, file.Close())
	assert.Equal(t, "<html></html>", string(content))
}

func TestBundlesOpenRefusesAnEscapingPath(t *testing.T) {
	r := newRig(t)
	r.install(t)

	_, err := r.ext.Decision.Open(demoID, "../crowbar.extension.yaml")

	require.ErrorIs(t, err, fault.ErrInvalid)
}

func TestBundlesUIDigest(t *testing.T) {
	r := newRig(t)
	r.install(t)

	digest, err := r.ext.Decision.UIDigest(demoID)

	require.NoError(t, err)
	assert.Contains(t, digest, "ui/index.html")
	assert.Len(t, digest, 1)
}

const demoSetting = "contributes:\n  settings:\n    - { key: demo.compact, section: Demo, title: Compact, description: Denser rows, type: boolean, default: false, scope: global }\n"

func withSettings(
	manifest string,
) string {
	return strings.Replace(manifest, "contributes:\n", demoSetting, 1)
}

func installEdited(
	t *testing.T,
	r *rig,
	edit func(manifest string) string,
) {
	t.Helper()
	if edit == nil {
		return
	}
	_, _, err := r.ext.Package.Install(context.Background(), packageAt(t, demoVersion, edit))
	require.NoError(t, err)
}

func TestInstalledAndSettings(t *testing.T) {
	tests := []struct {
		name          string
		edit          func(manifest string) string
		wantInstalled []domainextension.ID
		wantSettings  []registry.Setting
	}{
		{"nothing installed lists nothing", nil, nil, nil},
		{
			"an installed extension lists its declared settings",
			withSettings,
			[]domainextension.ID{demoID},
			[]registry.Setting{{Key: "demo.compact", Section: "Demo", Title: "Compact", Description: "Denser rows", Type: "boolean", Default: false, Scope: "global"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			installEdited(t, r, tt.edit)

			assert.Equal(t, tt.wantInstalled, r.ext.Registry.Installed())
			assert.Equal(t, tt.wantSettings, r.ext.Contribution.Settings(demoID))
		})
	}
}

func TestSafeMode(t *testing.T) {
	blamedExits := strings.Repeat(time.Now().UTC().Format(time.RFC3339Nano)+" demo\n", 3)
	tests := []struct {
		name  string
		exits string
		boot  func(*testing.T, *rig)
		want  health.SafeMode
	}{
		{"inactive before boot", "", skipBoot, health.SafeMode{}},
		{"inactive after a clean boot", "", bootOnce, health.SafeMode{}},
		{"active after a blamed boot", blamedExits, bootOnce, health.SafeMode{Active: true, Blamed: []domainextension.ID{demoID}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.recordExits(t, tt.exits)
			tt.boot(t, r)

			require.Equal(t, tt.want, r.ext.Contribution.SafeMode())
		})
	}
}

func skipBoot(
	_ *testing.T,
	_ *rig,
) {
}

func bootOnce(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	_, err := r.ext.Process.Boot(context.Background())
	require.NoError(t, err)
}

func TestStatus(t *testing.T) {
	tests := []struct {
		name  string
		calls int
		want  health.Status
	}{
		{"an extension that never ran", 0, health.Status{CacheEntries: 3}},
		{"an extension that served calls", 2, health.Status{Instances: 1, Memory: 4096, Calls: 2, CacheEntries: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			require.NoError(t, r.callTimes(t, tt.calls))

			status, err := r.ext.Registry.Status(demoID)

			require.NoError(t, err)
			status.P50, status.P95 = 0, 0
			require.Equal(t, tt.want, status)
		})
	}
}

func TestStatus_LatencyIsReportedAfterCalls(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	_, err := r.ext.Action.Action(context.Background(), demoID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")
	require.NoError(t, err)

	status, err := r.ext.Registry.Status(demoID)

	require.NoError(t, err)
	require.GreaterOrEqual(t, status.P95, status.P50)
	require.Positive(t, status.P95)
}

func TestImportPorts_EveryImportIsBound(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	_, err := r.ext.Action.Action(context.Background(), demoID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")
	require.NoError(t, err)
	require.Len(t, r.guest.hosts, 1)
	imports := reflect.ValueOf(r.guest.hosts[0])

	for i := range imports.NumField() {
		t.Run(imports.Type().Field(i).Name, func(t *testing.T) {
			require.False(t, imports.Field(i).IsNil())
		})
	}
}

type sweepCase struct {
	name       string
	grants     string
	revoke     registry.Capability
	allocation string
	alsoWrites bool
	linkedHome bool
	kept       bool
}

func TestRevokeSweepsWhatNoLongerReaches(t *testing.T) {
	tests := []sweepCase{
		{name: "the only fs grant", grants: "  - fs: read\n", revoke: registry.FSReadCapability},
		{name: "an allocated folder keeps everything", grants: "  - fs: read\n", revoke: registry.FSReadCapability, allocation: "/spaces/one", kept: true},
		{name: "another fs grant keeps everything", grants: "  - fs: read\n", revoke: registry.FSReadCapability, alsoWrites: true, kept: true},
		{name: "an allocated folder under a linked home keeps everything", grants: "  - fs: read\n", revoke: registry.FSReadCapability, allocation: "/spaces/one", linkedHome: true, kept: true},
		{name: "revoking another grant sweeps nothing", grants: "  - fs: read\n", revoke: registry.Capability("net:example.org"), kept: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt sweepCase) run(
	t *testing.T,
) {
	r := newRig(t)
	root := "/spaces/one"
	if tt.linkedHome {
		r.ports.CrowbarHome = linkedDir(t)
		root = filepath.Join(r.ports.CrowbarHome, "spaces", "one")
		r.ports.Spaces = Set{spaces: []space.Space{{ID: spaceOne, Root: root}}}
	}
	r.ports.Folders.Lister = ownedFolders{folders: []folder.Folder{
		{ID: "f1", OwnerKey: "worktree-a", Path: root + "/wt"},
		{ID: "f2", OwnerKey: "pending"},
	}}
	if tt.allocation != "" {
		r.ports.Folders.Allocations = allocatedUnder(r.ports.CrowbarHome + tt.allocation)
	}
	r.restart(t, nil)
	r.turnOnEdited(t, func(manifest string) string {
		manifest = strings.Replace(manifest, "grants:\n", "grants:\n"+tt.grants, 1)
		return strings.Replace(manifest, "contributes:\n", "contributes:\n  constraints: [move, file-write]\n", 1)
	})
	approveAll(t, r)
	if tt.alsoWrites {
		alsoApprove(t, r, registry.FSReadWriteCapability)
	}
	decorate(t, r, root)

	require.NoError(t, r.ext.Grant.Revoke(t.Context(), demoID.String()+":"+string(tt.revoke), decision()))

	require.Equal(t, !tt.kept, unignored(r))
	if tt.kept {
		requireLeft(t, r, 2, 2)
		return
	}
	requireLeft(t, r, 1, 1)
}

func linkedDir(
	t *testing.T,
) string {
	t.Helper()
	root := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(root, "real"), 0o700))
	require.NoError(t, os.Symlink(filepath.Join(root, "real"), filepath.Join(root, "link")))
	return filepath.Join(root, "link")
}

func approveAll(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	listed, err := r.ext.Grant.Grants(t.Context(), demoID)
	require.NoError(t, err)
	for _, held := range listed {
		require.NoError(t, r.ext.Grant.Approve(t.Context(), held.ID(), decision()))
	}
}

func alsoApprove(
	t *testing.T,
	r *rig,
	capability registry.Capability,
) {
	t.Helper()
	book, err := r.books.FindByKey(t.Context(), demoID)
	require.NoError(t, err)
	index := slices.IndexFunc(book.Grants, func(held registry.Grant) bool {
		return held.Capability == registry.FSReadCapability
	})
	require.GreaterOrEqual(t, index, 0)
	added := book.Grants[index]
	added.Capability = capability
	book.Grants = append(book.Grants, added)
	require.NoError(t, r.books.Save(t.Context(), *book))
}

func decorate(
	t *testing.T,
	r *rig,
	root string,
) {
	t.Helper()
	call := inSpaceOne()
	call.SpaceRoot = root
	r.guest.within = func(ctx context.Context) {
		hosts := r.guest.hosts[len(r.guest.hosts)-1]
		ignored, err := hosts.Folders.SetIgnorePatterns(ctx, spaceOne, "worktree-a", []string{"node_modules"})
		require.NoError(t, err)
		require.False(t, ignored.Failed, ignored.Err)
		for _, id := range []string{"f1", "f2"} {
			denied, err := hosts.Constraints.Set(ctx, wittypes.TargetFolder{Value: id}, []wittypes.Constraint{
				{On: wittypes.ConstrainedOpFileWrite, Effect: wittypes.EffectDeny, Reason: "locked"},
				{On: wittypes.ConstrainedOpMove, Effect: wittypes.EffectDeny, Reason: "pinned"},
			})
			require.NoError(t, err)
			require.False(t, denied.Failed, denied.Err)
		}
		badged, err := hosts.Decorations.Set(ctx, wittypes.TargetFile{Value: witabi.Tuple2[string, string]{F0: spaceOne, F1: root + "/wt/a"}}, "row.badges", []wittypes.Decoration{
			wittypes.DecorationBadge{Value: wittypes.Badge{Tone: wittypes.ToneMuted}},
			wittypes.DecorationBadge{Value: wittypes.Badge{Text: new("M"), Tone: wittypes.ToneWarning}},
		})
		require.NoError(t, err)
		require.False(t, badged.Failed, badged.Err)
	}
	_, err := r.ext.Action.Action(t.Context(), demoID, "demo.act", event.UserOrigin(), call, "{}")
	require.NoError(t, err)
	r.guest.within = nil
}

func requireLeft(
	t *testing.T,
	r *rig,
	rules int,
	badges int,
) {
	t.Helper()
	for _, id := range []string{"f1", "f2"} {
		held, err := r.ext.View.Constraints(t.Context(), demoID, id)
		require.NoError(t, err)
		require.Len(t, held, rules, id)
	}
	snapshot, err := r.ext.View.Decorations(t.Context(), spaceOne)
	require.NoError(t, err)
	require.Len(t, snapshot.Entries, 1)
	var items []json.RawMessage
	require.NoError(t, json.Unmarshal(snapshot.Entries[0].Items, &items))
	require.Len(t, items, badges)
}

func unignored(
	r *rig,
) bool {
	return slices.ContainsFunc(r.ignore.calls, func(call ignoreCall) bool {
		return call.key == "worktree-a" && call.patterns == nil
	})
}

func TestAFolderMayLieInAnAllocationUnderALinkedHome(t *testing.T) {
	r := newRig(t)
	r.ports.CrowbarHome = linkedDir(t)
	allocation := filepath.Join(r.ports.CrowbarHome, "spaces", "one")
	r.ports.Folders.Allocations = allocatedUnder(allocation)
	r.restart(t, nil)
	r.turnOn(t)
	var result witabi.Result[wittypes.Folder, wittypes.Error]
	var failure error
	r.guest.within = func(ctx context.Context) {
		path := allocation + "/wt"
		result, failure = r.guest.hosts[len(r.guest.hosts)-1].Folders.Upsert(ctx, wittypes.FolderSpec{
			SpaceId: spaceOne,
			Key:     "worktree-a",
			Path:    &path,
			Style:   wittypes.Style{Font: wittypes.FontText, TitleFrom: wittypes.TitleFromLabel, Label: "a"},
			State:   wittypes.FolderStateReady{},
		}, nil)
	}

	_, err := r.ext.Action.Action(t.Context(), demoID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")

	require.NoError(t, err)
	require.NoError(t, failure)
	require.False(t, result.Failed, result.Err)
}

type crashCase struct {
	name     string
	failures int
	want     domainhealth.State
	reason   string
	tornDown bool
}

func TestACrashedExtensionIsLikeOneThatIsOff(t *testing.T) {
	tests := []crashCase{
		{name: "one that failed to start twice may still run", failures: ceiling.FailuresInARow - 1, want: domainhealth.StateHealthy},
		{name: "the third failure to start tears it down", failures: ceiling.FailuresInARow, want: domainhealth.StateCrashed, reason: "bad module", tornDown: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (tt crashCase) check(
	t *testing.T,
) {
	r := newRig(t)
	r.ports.Folders.Lister = ownedFolders{folders: []folder.Folder{
		{ID: "f1", OwnerKey: "worktree-a", Path: "/spaces/one/wt"},
		{ID: "f2", OwnerKey: "pending"},
	}}
	r.restart(t, nil)
	r.turnOnEdited(t, func(manifest string) string {
		manifest = strings.Replace(manifest, "grants:\n", "grants:\n  - fs: read\n", 1)
		return strings.Replace(manifest, "contributes:\n", "contributes:\n  constraints: [move, file-write]\n", 1)
	})
	approveAll(t, r)
	r.ext.Space.SpaceOpened(spaceOne)
	r.ext.Space.SpaceOpened(spaceTwo)
	decorate(t, r, "/spaces/one")
	opID, err := extension.StartOperation(t.Context(), t, r.ext, demoID)
	require.NoError(t, err)
	timers := extension.RecordTimers(t, r.ext)
	waitID := r.ext.Wait.Pending(demoID, 1<<40, []byte(`{}`), "topic")
	var locked []bool
	r.ignore.during = func() { locked = append(locked, extension.CrashTeardownLocked(t, r.ext)) }

	r.failToStart(t, tt.failures)

	held := r.ext.Registry.Health(demoID)
	require.Equal(t, tt.want, held.State)
	require.Contains(t, held.Reason, tt.reason)
	require.Equal(t, tt.tornDown, unignored(r))
	require.Equal(t, tt.tornDown, len(locked) > 0)
	require.NotContains(t, locked, false)
	require.Equal(t, tt.tornDown, slices.Contains(timers.Events(), "unregister demo"))
	require.Equal(t, tt.tornDown, r.ext.Wait.Complete(demoID, waitID, []byte(`{}`)) != nil)
	require.Equal(t, tt.tornDown, r.finish.failed[opID] == "Demo is off")
	rules, err := r.ext.View.Constraints(t.Context(), demoID, "f1")
	require.NoError(t, err)
	require.NotEmpty(t, rules, "a crash must not lift the protection the extension set")
	snapshot, err := r.ext.View.Decorations(t.Context(), spaceOne)
	require.NoError(t, err)
	require.NotEmpty(t, snapshot.Entries, "nor hide what shows it")
	if !tt.tornDown {
		return
	}
	_, err = r.installAt(t, nextVersion, identity)
	require.NoError(t, err)
	require.NotContains(t, timers.Events(), "register demo")
	errands := extension.RecordErrands(t, r.ext)
	locked = nil
	timers.During = func() { locked = append(locked, extension.CrashTeardownLocked(t, r.ext)) }

	r.ext.Power.Restart(demoID)

	require.Equal(t, []bool{true}, locked)
	require.Contains(t, timers.Events(), "register demo")
	require.ElementsMatch(t, activationsIn(spaceOne, spaceTwo), errands.Sent)
	require.Equal(t, domainhealth.Health{State: domainhealth.StateHealthy}, r.ext.Registry.Health(demoID))
}

func TestARestartedExtensionIsNotTornDownByAnOlderCrash(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	timers := extension.RecordTimers(t, r.ext)

	extension.TearDownCrashed(t, r.ext, demoID)

	require.Empty(t, timers.Events())
	require.Empty(t, r.ignore.calls)
}

func TestAnExtensionThatCannotStartStopsItsProcesses(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.failToStart(t, ceiling.FailuresInARow-1)
	r.guest.openErr = errors.New("bad module")
	proc, _ := r.hold(t)
	r.clock.forget()
	third := make(chan error, 1)
	go func() { third <- r.callTimes(t, 1) }()

	limits := broker.DefaultLimits()
	r.clock.awaitArmed(t, limits.DrainWait)
	r.clock.advance(limits.DrainWait)
	r.clock.awaitArmed(t, limits.Grace)
	r.clock.advance(limits.Grace)

	_, err := proc.Wait(t.Context())
	require.ErrorIs(t, err, fault.ErrCancelled)
	require.ErrorIs(t, <-third, r.guest.openErr)
}

type lateWrites struct {
	ignored     string
	constrained string
	decorated   string
	started     string
	statused    error
	reported    error
}

func writeEverything(
	ctx context.Context,
	hosts wit.Imports,
) (
	refused lateWrites,
	broken error,
) {
	ignored, first := hosts.Folders.SetIgnorePatterns(ctx, spaceOne, "worktree-a", []string{"late"})
	refused.ignored = unavailableText(ignored.Err)
	constrained, second := hosts.Constraints.Set(ctx, wittypes.TargetFolder{Value: "f1"}, []wittypes.Constraint{
		{On: wittypes.ConstrainedOpMove, Effect: wittypes.EffectDeny, Reason: "late"},
	})
	refused.constrained = unavailableText(constrained.Err)
	decorated, third := hosts.Decorations.Set(ctx, wittypes.TargetFile{Value: witabi.Tuple2[string, string]{F0: spaceOne, F1: "/spaces/one/wt/a"}}, "row.badges", []wittypes.Decoration{
		wittypes.DecorationBadge{Value: wittypes.Badge{Tone: wittypes.ToneMuted}},
	})
	refused.decorated = unavailableText(decorated.Err)
	started, fourth := hosts.Operations.Start(ctx, "demo.job", "late", nil, nil)
	refused.started = unavailableText(started.Err)
	refused.statused = hosts.Log.Status(ctx, []witabi.Tuple2[wittypes.Tone, string]{{F0: wittypes.ToneWarning, F1: "late"}})
	refused.reported = hosts.Log.Facts(ctx, "late", []witlog.Fact{{Label: "late"}})
	return refused, errors.Join(first, second, third, fourth)
}

func unavailableText(
	wired wittypes.Error,
) string {
	unavailable, ok := wired.(wittypes.ErrorUnavailable)
	if !ok {
		return fmt.Sprintf("not refused as unavailable: %#v", wired)
	}
	return unavailable.Value
}

func disableDemo(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	require.NoError(t, r.ext.Power.Disable(t.Context(), demoID))
}

func (r *rig) failToStart(
	t *testing.T,
	times int,
) {
	t.Helper()
	require.NoError(t, r.ext.Process.Drain(t.Context(), demoID))
	r.guest.openErr = errors.New("bad module")
	for range times {
		require.ErrorIs(t, r.callTimes(t, 1), r.guest.openErr)
	}
	r.guest.openErr = nil
}

func crashDemo(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.failToStart(t, ceiling.FailuresInARow)
}

type lateWriteCase struct {
	name string
	stop func(t *testing.T, r *rig)
	want string
}

func TestAnExtensionThatIsNotOnCannotWrite(t *testing.T) {
	tests := []lateWriteCase{
		{"off", disableDemo, "demo is off"},
		{"crashed", crashDemo, "Demo is off"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

type parkedWriter struct {
	parked  chan struct{}
	release chan struct{}
	once    sync.Once
	refused lateWrites
	broken  error
}

func (p *parkedWriter) park(
	ctx context.Context,
	g *guest,
) {
	first := false
	p.once.Do(func() { first = true })
	if !first {
		return
	}
	hosts := g.hosts[0]
	close(p.parked)
	<-p.release
	p.refused, p.broken = writeEverything(ctx, hosts)
}

func (tt lateWriteCase) check(t *testing.T) {
	r := newRig(t)
	r.ports.Folders.Lister = ownedFolders{folders: []folder.Folder{{ID: "f1", OwnerKey: "worktree-a", Path: "/spaces/one/wt"}}}
	r.restart(t, nil)
	r.turnOnEdited(t, readsAndConstrainsMoves)
	approveAll(t, r)
	r.ext.Space.SpaceOpened(spaceOne)
	writer := &parkedWriter{parked: make(chan struct{}), release: make(chan struct{})}
	r.guest.within = func(ctx context.Context) { writer.park(ctx, r.guest) }
	done := make(chan error, 1)
	go func() { done <- r.callTimes(t, 1) }()
	<-writer.parked

	tt.stop(t, r)
	r.ignore.calls = nil
	close(writer.release)
	require.NoError(t, <-done)
	require.NoError(t, writer.broken)

	refused := writer.refused
	require.ErrorContains(t, errors.New(refused.ignored), tt.want)
	refused.ignored = tt.want
	require.Equal(t, lateWrites{ignored: tt.want, constrained: tt.want, decorated: tt.want, started: tt.want, statused: refused.statused, reported: refused.reported}, refused)
	require.ErrorIs(t, refused.statused, fault.ErrUnavailable)
	require.ErrorIs(t, refused.reported, fault.ErrUnavailable)
	require.Zero(t, r.ext.Registry.Facts(demoID))
	require.Empty(t, r.ignore.calls)
	rules, err := r.ext.View.Constraints(t.Context(), demoID, "f1")
	require.NoError(t, err)
	require.Empty(t, rules)
	snapshot, err := r.ext.View.Decorations(t.Context(), spaceOne)
	require.NoError(t, err)
	require.Empty(t, snapshot.Entries)
}

func readsAndConstrainsMoves(
	manifest string,
) string {
	manifest = strings.Replace(manifest, "grants:\n", "grants:\n  - fs: read\n", 1)
	return strings.Replace(manifest, "contributes:\n", "contributes:\n  constraints: [move]\n", 1)
}

func TestTurningACrashedExtensionOffAndOnLeavesItCrashed(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.ext.Space.SpaceOpened(spaceOne)
	crashDemo(t, r)
	timers := extension.RecordTimers(t, r.ext)
	errands := extension.RecordErrands(t, r.ext)

	require.NoError(t, r.ext.Power.Disable(t.Context(), demoID))
	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))

	require.Equal(t, domainhealth.StateCrashed, r.ext.Registry.Health(demoID).State)
	require.NotContains(t, timers.Events(), "register demo")
	require.Empty(t, errands.Sent)

	r.ext.Power.Restart(demoID)

	require.Contains(t, timers.Events(), "register demo")
	require.Equal(t, activationsIn(spaceOne), errands.Sent)
	require.Equal(t, domainhealth.StateHealthy, r.ext.Registry.Health(demoID).State)
}

func toolOwner(
	id string,
) func(manifest string) string {
	return func(manifest string) string {
		manifest = strings.Replace(manifest, "id: demo\nname: Demo\n", "id: "+id+"\nname: "+id+"\n", 1)
		manifest = strings.Replace(manifest, "emit: [demo.changed]", "emit: ["+id+".changed]", 1)
		return asksForMore(manifest)
	}
}

func TestAnExtensionNamesTheAgentsWithNoRoomForIt(t *testing.T) {
	r := newRig(t)
	wide := tool.Limits{ProviderID: "wide", Servers: 4}
	narrow := tool.Limits{ProviderID: "narrow", Servers: 3}
	r.limits.held = []tool.Limits{narrow, {ProviderID: "unlimited"}, wide}
	want := [][]tool.Limits{nil, nil, {narrow}, {narrow, wide}}
	ids := []domainextension.ID{}
	for index := range want {
		id := domainextension.ID(fmt.Sprintf("e%02d", index))
		ids = append(ids, id)
		_, err := r.installAt(t, demoVersion, toolOwner(id.String()))
		require.NoError(t, err)
		require.NoError(t, r.ext.Power.Enable(t.Context(), id, registry.Decision{Client: "local"}))
	}

	for index, id := range ids {
		by, err := r.ext.Registry.LeftOutBy(t.Context(), id)
		require.NoError(t, err)
		require.Equal(t, want[index], by, id)
	}
}

func TestLeftOutByTellsWhyTheLimitsCannotBeRead(t *testing.T) {
	r := newRig(t)
	r.limits.err = errors.New("no descriptors")

	_, err := r.ext.Registry.LeftOutBy(t.Context(), demoID)

	require.ErrorIs(t, err, r.limits.err)
}

func (r *rig) report(
	t *testing.T,
) {
	t.Helper()
	r.guest.within = func(ctx context.Context) {
		log := r.guest.hosts[0].Log
		assert.NoError(t, log.Status(ctx, []witabi.Tuple2[wittypes.Tone, string]{{F0: wittypes.ToneWarning, F1: "Not signed in"}}))
		assert.NoError(t, log.Facts(ctx, "Programs", []witlog.Fact{{Label: "Git", Value: "2.54.0", Tone: wittypes.TonePositive}}))
	}
	require.NoError(t, r.callTimes(t, 2))
	r.guest.within = nil
}

type reportCase struct {
	name string
	stop func(t *testing.T, r *rig)
}

func (tt reportCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.signals.sent = nil
	r.report(t)
	changed := event.Signal{Name: event.ExtensionChanged, Target: demoID.String()}
	require.Equal(t, []notice.StatusLine{{Tone: "warning", Text: "Not signed in"}}, r.ext.Registry.StatusLines(demoID))
	require.Equal(t, notice.Facts{Title: "Programs", Rows: []notice.Fact{{Label: "Git", Value: "2.54.0", Tone: "positive"}}}, r.ext.Registry.Facts(demoID))
	require.Equal(t, []event.Signal{changed, changed}, r.signals.sent)

	tt.stop(t, r)

	require.Empty(t, r.ext.Registry.StatusLines(demoID))
	require.Zero(t, r.ext.Registry.Facts(demoID))
}

func uninstallDemo(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	disableDemo(t, r)
	require.NoError(t, r.ext.Package.Remove(t.Context(), demoID))
}

func updateDemo(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	_, err := r.installAt(t, nextVersion, identity)
	require.NoError(t, err)
	require.Equal(t, nextVersion, r.held(t).Current.Version.String())
}

func TestWhatAnExtensionReportsIsShownUntilItStops(t *testing.T) {
	tests := []reportCase{
		{"off", disableDemo},
		{"uninstalled", uninstallDemo},
		{"crashed", crashDemo},
		{"updated", updateDemo},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestTheKeychainStateIsAskedAtEachRead(t *testing.T) {
	r := newRig(t)

	available, err := r.ext.Registry.KeychainAvailable(t.Context())

	require.NoError(t, err)
	require.True(t, available)
	gone, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = r.ext.Registry.KeychainAvailable(gone)
	require.ErrorIs(t, err, context.Canceled)
}

type deniedCase struct {
	name   string
	grants string
	want   int
}

func TestDeniedGrantsAreCounted(t *testing.T) {
	tests := []deniedCase{
		{name: "two refused imports", want: 2},
		{name: "an allowed one", grants: "  - secret\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func readSecretTwice(
	ctx context.Context,
	t *testing.T,
	g *guest,
) {
	t.Helper()
	for range 2 {
		_, err := g.hosts[0].Secret.Get(ctx, "token")
		assert.NoError(t, err)
	}
}

func (tt deniedCase) check(t *testing.T) {
	r := newRig(t)
	r.turnOnEdited(t, func(manifest string) string {
		return strings.Replace(manifest, "grants:\n", "grants:\n"+tt.grants, 1)
	})
	r.guest.within = func(ctx context.Context) { readSecretTwice(ctx, t, r.guest) }

	require.NoError(t, r.callTimes(t, 1))

	status, err := r.ext.Registry.Status(demoID)
	require.NoError(t, err)
	require.Equal(t, tt.want, status.DeniedGrants)
}

func (r *rig) review(
	t *testing.T,
) string {
	t.Helper()
	digest, err := r.ext.Decision.Review(t.Context(), demoID)
	require.NoError(t, err)
	require.NotEmpty(t, digest)
	return digest
}

func (r *rig) revokedOnce(
	t *testing.T,
) (
	states map[registry.Capability]string,
) {
	t.Helper()
	r.turnOn(t)
	require.NoError(t, r.ext.Grant.Revoke(t.Context(), "demo:net:example.org", decision()))
	require.NoError(t, r.ext.Power.Disable(t.Context(), demoID))
	return r.states(t)
}

func (r *rig) states(
	t *testing.T,
) (
	states map[registry.Capability]string,
) {
	t.Helper()
	grants, err := r.ext.Grant.Grants(t.Context(), demoID)
	require.NoError(t, err)
	states = map[registry.Capability]string{}
	for _, item := range grants {
		states[item.Capability] = string(item.State)
	}
	return states
}

func TestEnable_WithWhatThePersonSaw(t *testing.T) {
	tests := []struct {
		name     string
		reviewed func(current string) string
		conflict bool
		want     string
		on       bool
	}{
		{name: "approves all of it, what was revoked once too", reviewed: func(current string) string { return current }, want: "approved", on: true},
		{name: "nothing changes when it is not what would be approved now", reviewed: func(string) string { return "stale" }, conflict: true, want: "revoked"},
		{name: "without it only what waits is approved", reviewed: func(string) string { return "" }, want: "revoked", on: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.revokedOnce(t)
			seen := decision()
			seen.Reviewed = tt.reviewed(r.review(t))

			err := r.ext.Power.Enable(t.Context(), demoID, seen)

			require.Equal(t, tt.conflict, err != nil && problem.CodeOf(err) == problem.Conflict, err)
			require.Equal(t, tt.want, r.states(t)["net:example.org"])
			require.Equal(t, tt.on, r.ext.Registry.On(demoID))
		})
	}
}

type breaking func(
	t *testing.T,
	r *rig,
)

func refuseRecords(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	records, ok := r.records.(*memory[registry.Record, domainextension.ID])
	require.True(t, ok)
	records.refuse = diskFull{}
}

func failMigration(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.guest.migrated = badSchema()
}

func TestEnable_AFailureLeavesItOffWithWhatWasApprovedBefore(t *testing.T) {
	tests := []struct {
		name   string
		breaks breaking
	}{
		{name: "the switch cannot be written", breaks: refuseRecords},
		{name: "its storage cannot be migrated", breaks: failMigration},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.install(t)
			require.NoError(t, r.ext.Grant.Approve(t.Context(), "demo:net:example.org", decision()))
			require.NoError(t, r.ext.Grant.Revoke(t.Context(), "demo:net:example.org", decision()))
			before := r.states(t)
			seen := decision()
			seen.Reviewed = r.review(t)
			tt.breaks(t, r)

			err := r.ext.Power.Enable(t.Context(), demoID, seen)

			require.Error(t, err)
			require.Equal(t, before, r.states(t))
			require.False(t, r.ext.Registry.On(demoID))
			require.Equal(t, "disabled", string(r.held(t).Desired))
		})
	}
}

func TestAccept_WithWhatThePersonSaw(t *testing.T) {
	tests := []struct {
		name     string
		reviewed func(waiting string) string
		applied  bool
	}{
		{name: "what waits is accepted", reviewed: func(waiting string) string { return waiting }, applied: true},
		{name: "the digest of what is installed is not the update's", reviewed: func(string) string { return "stale" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			current := r.review(t)
			r.stageWidened(t, identity)
			waiting, found, err := r.ext.Decision.Waiting(t.Context(), demoID)
			require.NoError(t, err)
			require.True(t, found)
			require.NotEqual(t, current, waiting.Digest)
			require.Equal(t, current, r.review(t))
			before := r.states(t)
			seen := decision()
			seen.Reviewed = tt.reviewed(waiting.Digest)

			err = r.ext.Decision.Accept(t.Context(), demoID, seen)

			require.Equal(t, !tt.applied, err != nil && problem.CodeOf(err) == problem.Conflict, err)
			require.Equal(t, tt.applied, r.held(t).Staged == nil)
			require.Equal(t, tt.applied, len(r.states(t)) > len(before))
		})
	}
}

func TestReview_IsTheSameForTheSameRelease(t *testing.T) {
	r := newRig(t)
	r.bootGit(t, "1.0.0", identity)
	first, err := r.ext.Decision.Review(t.Context(), gitID)
	require.NoError(t, err)

	for range 20 {
		r.bootGit(t, "1.0.0", identity)
		again, err := r.ext.Decision.Review(t.Context(), gitID)
		require.NoError(t, err)
		require.Equal(t, first, again)
	}
}
