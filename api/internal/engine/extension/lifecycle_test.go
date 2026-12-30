package extension_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/setting"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	domainbundle "github.com/char2cs/crowbar/api/internal/domain/extension/bundle"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"

	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"

	contentblob "github.com/char2cs/crowbar/api/internal/adapter/blob"
	adapterextension "github.com/char2cs/crowbar/api/internal/adapter/extension"
	"github.com/char2cs/crowbar/api/internal/adapter/extension/blob"
	"github.com/char2cs/crowbar/api/internal/adapter/extension/document"
	entrystore "github.com/char2cs/crowbar/api/internal/adapter/extension/entry"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite"
	"github.com/char2cs/crowbar/api/internal/adapter/store/sqlite/gormstore"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	domainstorage "github.com/char2cs/crowbar/api/internal/domain/storage"
	"github.com/char2cs/crowbar/api/internal/domain/storage/changeset"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/inflight"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	portstorage "github.com/char2cs/crowbar/api/internal/engine/extension/port/storage"
	portstore "github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/record"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	witstorage "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/storage"
	"github.com/char2cs/crowbar/api/internal/engine/extension/wire"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

var _ extensionlife.CommandPackages = struct {
	extension.Package
	extension.Decision
}{}

func TestInstall(t *testing.T) {
	tests := []struct {
		name string
		path func(t *testing.T) string
		run  func(t *testing.T, r *rig, path string)
	}{
		{"records the package as installed and off", packageOf, func(
			t *testing.T,
			r *rig,
			path string,
		) {
			t.Helper()
			installed, _, err := r.ext.Package.Install(context.Background(), path)

			require.NoError(t, err)
			require.Equal(t, demoID, installed.ID)
			require.Equal(t, demoVersion, installed.Current.Version.String())
			require.Equal(t, "off", string(installed.State))
		}},
		{"registers the package's grants for approval", packageOf, func(
			t *testing.T,
			r *rig,
			path string,
		) {
			t.Helper()
			_, _, err := r.ext.Package.Install(context.Background(), path)
			require.NoError(t, err)

			_, err = r.ext.Grant.Grants(context.Background(), demoID)

			require.NoError(t, err)
		}},
		{"installing the same package again is a no-op", packageOf, func(
			t *testing.T,
			r *rig,
			path string,
		) {
			t.Helper()
			_, _, err := r.ext.Package.Install(context.Background(), path)
			require.NoError(t, err)

			again, _, err := r.ext.Package.Install(context.Background(), path)

			require.NoError(t, err)
			require.Equal(t, demoVersion, again.Current.Version.String())
		}},
		{"refuses a file that is not a package", func(t *testing.T) string {
			t.Helper()
			return t.TempDir()
		}, func(
			t *testing.T,
			r *rig,
			path string,
		) {
			t.Helper()
			_, _, err := r.ext.Package.Install(context.Background(), path)

			require.Error(t, err)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t), tt.path(t))
		})
	}
}

func TestRemove(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(t *testing.T, r *rig)
		wantErr error
	}{
		{"refuses while the extension is on", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
		}, registry.ErrStillOn},
		{"removes an installed extension that is off", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			tt.prepare(t, r)

			err := r.ext.Package.Remove(context.Background(), demoID)

			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestBeginRemoval(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(t *testing.T, r *rig)
		wantErr error
	}{
		{"refuses while the extension is on", turnOnRig, registry.ErrStillOn},
		{"keeps an extension that is off recorded as uninstalling", installRig, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			tt.prepare(t, r)

			err := r.ext.Package.BeginRemoval(t.Context(), demoID)

			require.ErrorIs(t, err, tt.wantErr)
			requireRemovableUnless(t, r, tt.wantErr)
		})
	}
}

func turnOnRig(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.turnOn(t)
}

func installRig(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.install(t)
}

func requireRemovableUnless(
	t *testing.T,
	r *rig,
	refused error,
) {
	t.Helper()
	if refused != nil {
		return
	}
	require.NoError(t, r.ext.Package.Remove(t.Context(), demoID))
}

func TestRemoveCleansUp(t *testing.T) {
	r := newRig(t)
	r.install(t)

	require.NoError(t, r.ext.Package.Remove(t.Context(), demoID))

	require.NoDirExists(t, filepath.Join(r.home, string(demoID)))
	listed, err := r.ext.Grant.Grants(t.Context(), demoID)
	require.NoError(t, err)
	require.Empty(t, listed)
}

func (r *rig) stageWidened(
	t *testing.T,
	edit func(manifest string) string,
) {
	t.Helper()
	staged, err := r.installAt(t, nextVersion, func(manifest string) string {
		return edit(widened(manifest))
	})
	require.NoError(t, err)
	require.NotNil(t, staged.Staged)
}

func TestAccept_AppliesTheStagedUpdate(t *testing.T) {
	r := newRig(t)
	r.install(t)
	r.stageWidened(t, identity)

	require.NoError(t, r.ext.Decision.Accept(context.Background(), demoID, decision()))

	held := r.held(t)
	require.Equal(t, nextVersion, held.Current.Version.String())
	require.Nil(t, held.Staged)
	require.Equal(t, "off", string(held.State))
	granted, err := r.ext.Grant.Grants(context.Background(), demoID)
	require.NoError(t, err)
	require.Len(t, granted, 2)
	approved := 0
	for _, item := range granted {
		if string(item.State) == "approved" {
			approved++
		}
	}
	require.Equal(t, 1, approved)
}

func (r *rig) announcedNames() (names func() []string) {
	var seen []string
	r.signals.on = func(sig event.Signal) {
		entry, _ := r.reg.Records.Entry(demoID)
		seen = append(seen, string(sig.Name)+" "+entry.Name)
	}
	return func() []string { return seen }
}

func TestInstallAndAccept_AnnounceTheManifestOnceItIsHeld(t *testing.T) {
	r := newRig(t)
	announced := r.announcedNames()

	r.install(t)
	require.Equal(t, []string{"extension.changed Demo"}, announced())

	r.stageWidened(t, renamed)
	require.NoError(t, r.ext.Decision.Accept(t.Context(), demoID, decision()))
	require.Equal(t, []string{"extension.changed Demo", "extension.changed Demo Two"}, announced())
}

func TestAccept_SwapsTheLiveContributionsOfAnEnabledExtension(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.stageWidened(t, renamed)

	require.NoError(t, r.ext.Decision.Accept(context.Background(), demoID, decision()))

	entries := r.reg.Cataloguing.Contributions().Entries
	require.Len(t, entries, 1)
	require.Equal(t, "Demo Two", entries[0].Name)
	require.NoError(t, r.callTimes(t, 1))
}

func TestAccept_DrainsTheRunningInstancesFirst(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	require.NoError(t, r.callTimes(t, 1))
	r.stageWidened(t, identity)
	opened := r.guest.instances()

	require.NoError(t, r.ext.Decision.Accept(context.Background(), demoID, decision()))
	require.NoError(t, r.callTimes(t, 1))

	require.Equal(t, opened+1, r.guest.instances())
}

func TestAccept_NothingStaged(t *testing.T) {
	r := newRig(t)
	r.install(t)

	require.Error(t, r.ext.Decision.Accept(context.Background(), demoID, decision()))
	require.Error(t, r.ext.Decision.Accept(context.Background(), "ghost", decision()))
}

const (
	nextVersion = "2.0.0"
	migrateExit = "migrate"
)

func grownStorage(
	manifest string,
) string {
	return strings.Replace(manifest, "storage-version: 1", "storage-version: 2", 1)
}

func widened(
	manifest string,
) string {
	return strings.Replace(manifest, "net: [example.org]", "net: [example.org, other.org]", 1)
}

func renamed(
	manifest string,
) string {
	return strings.Replace(manifest, "name: Demo\n", "name: Demo Two\n", 1)
}

func (r *rig) installAt(
	t *testing.T,
	version string,
	edit func(manifest string) string,
) (
	*registry.Record,
	error,
) {
	t.Helper()
	installed, _, err := r.ext.Package.Install(context.Background(), packageAt(t, version, edit))
	return installed, err
}

func (r *rig) held(
	t *testing.T,
) *registry.Record {
	t.Helper()
	held, err := r.reg.Records.Find(context.Background(), demoID)
	require.NoError(t, err)
	return held
}

func TestUpdate_AppliesWhenGrantsAreNotWidened(t *testing.T) {
	tests := []struct {
		name     string
		edit     func(manifest string) string
		storage  int
		migrates int
	}{
		{"same storage version", identity, 1, 0},
		{"grown storage version migrates", grownStorage, 2, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)

			updated, err := r.installAt(t, nextVersion, tt.edit)

			require.NoError(t, err)
			require.Equal(t, nextVersion, updated.Current.Version.String())
			require.Nil(t, updated.Staged)
			require.Equal(t, tt.storage, updated.StorageVersion)
			require.Len(t, r.guest.called(migrateExit), tt.migrates)
			require.FileExists(t, filepath.Join(r.home, string(demoID), nextVersion, demoWasmName))
			require.NoDirExists(t, filepath.Join(r.home, string(demoID), demoVersion))
		})
	}
}

func TestUpdate_WidenedGrantsWaitInReview(t *testing.T) {
	r := newRig(t)
	r.install(t)

	staged, err := r.installAt(t, nextVersion, widened)

	require.NoError(t, err)
	require.Equal(t, demoVersion, staged.Current.Version.String())
	require.NotNil(t, staged.Staged)
	require.Equal(t, nextVersion, staged.Staged.Version.String())
	require.Empty(t, r.guest.called(migrateExit))
}

func TestUpdate_Refusals(t *testing.T) {
	tests := []struct {
		name    string
		version string
		edit    func(manifest string) string
	}{
		{"lower version", "0.9.0", identity},
		{"same version with another package", demoVersion, renamed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.install(t)

			_, err := r.installAt(t, tt.version, tt.edit)

			require.Error(t, err)
			held := r.held(t)
			require.Equal(t, demoVersion, held.Current.Version.String())
			require.Nil(t, held.Staged)
		})
	}
}

func TestUpdate_ReinstallingTheSamePackageKeepsApprovals(t *testing.T) {
	r := newRig(t)
	path := packageOf(t)
	_, _, err := r.ext.Package.Install(context.Background(), path)
	require.NoError(t, err)
	require.NoError(t, r.ext.Grant.Approve(context.Background(), firstGrant(t, r), decision()))
	before, err := r.ext.Grant.Grants(context.Background(), demoID)
	require.NoError(t, err)

	_, _, err = r.ext.Package.Install(context.Background(), path)

	require.NoError(t, err)
	after, err := r.ext.Grant.Grants(context.Background(), demoID)
	require.NoError(t, err)
	require.Equal(t, before, after)
}

func (r *rig) crashAfterPointerSwap(
	t *testing.T,
) {
	t.Helper()
	pointer := filepath.Join(r.home, string(demoID), ".current")
	require.NoError(t, os.WriteFile(pointer, []byte(nextVersion+"\n"+demoVersion+"\n"), 0o600))
}

func TestRecover_FinishesAnUpdateWhoseSwapWasWritten(t *testing.T) {
	tests := []struct {
		name     string
		edit     func(manifest string) string
		migrates int
		storage  int
	}{
		{"without a storage change", identity, 0, 1},
		{"with a storage change", grownStorage, 1, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.stageWidened(t, tt.edit)
			r.crashAfterPointerSwap(t)

			_, err := r.ext.Process.Boot(context.Background())

			require.NoError(t, err)
			held := r.held(t)
			require.Equal(t, nextVersion, held.Current.Version.String())
			require.Nil(t, held.Staged)
			require.Equal(t, tt.storage, held.StorageVersion)
			require.Len(t, r.guest.called(migrateExit), tt.migrates)
		})
	}
}

func TestRecover_LeavesAStagedUpdateWhoseSwapWasNeverWritten(t *testing.T) {
	r := newRig(t)
	r.install(t)
	r.stageWidened(t, identity)

	_, err := r.ext.Process.Boot(context.Background())

	require.NoError(t, err)
	held := r.held(t)
	require.Equal(t, demoVersion, held.Current.Version.String())
	require.NotNil(t, held.Staged)
}

func TestRecover_AFailedMigrateSwapsBack(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.stageWidened(t, grownStorage)
	r.crashAfterPointerSwap(t)
	r.guest.migrated.Failed = true
	r.guest.migrated.Err = "bad schema"

	_, err := r.ext.Process.Boot(context.Background())

	require.ErrorContains(t, err, "bad schema")
	held := r.held(t)
	require.Equal(t, demoVersion, held.Current.Version.String())
	require.Nil(t, held.Staged)
}

func TestUpdate_MigratesFromTheStoredVersion(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	_, err := r.installAt(t, nextVersion, grownStorage)

	require.NoError(t, err)
	calls := r.guest.called(migrateExit)
	require.Len(t, calls, 1)
	require.Equal(t, []any{uint32(1)}, calls[0].args)
}

func TestAccept_MigratesWhenStorageGrew(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.stageWidened(t, grownStorage)

	require.NoError(t, r.ext.Decision.Accept(context.Background(), demoID, decision()))

	require.Len(t, r.guest.called(migrateExit), 1)
	require.Equal(t, 2, r.held(t).StorageVersion)
}

func TestRecover_ABlamedMigrationIsNotRunAgain(t *testing.T) {
	blamedExits := strings.Repeat(time.Now().UTC().Format(time.RFC3339Nano)+" demo\n", 3)
	tests := []struct {
		name     string
		exits    string
		version  string
		migrates int
		storage  int
	}{
		{"a blamed migration is rolled back", blamedExits, demoVersion, 0, 1},
		{"an unblamed migration runs", "", nextVersion, 1, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.stageWidened(t, grownStorage)
			r.crashAfterPointerSwap(t)
			r.recordExits(t, tt.exits)

			_, err := r.ext.Process.Boot(context.Background())

			require.NoError(t, err)
			held := r.held(t)
			require.Equal(t, tt.version, held.Current.Version.String())
			require.Nil(t, held.Staged)
			require.Equal(t, tt.storage, held.StorageVersion)
			require.Len(t, r.guest.called(migrateExit), tt.migrates)
			pointer, err := os.ReadFile(filepath.Join(r.home, string(demoID), ".current"))
			require.NoError(t, err)
			require.True(t, strings.HasPrefix(string(pointer), tt.version+"\n"))
		})
	}
}

func (r *rig) keepMarkers(
	t *testing.T,
	seen *[]inflight.Marker,
) func(context.Context) {
	t.Helper()
	return func(context.Context) {
		marker, err := inflight.ReadMarker(r.state)
		require.NoError(t, err)
		*seen = append(*seen, marker)
	}
}

func TestMigrate_IsMarkedInFlight(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"at update", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			_, err := r.installAt(t, nextVersion, grownStorage)
			require.NoError(t, err)
		}},
		{"at accept", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.stageWidened(t, grownStorage)
			require.NoError(t, r.ext.Decision.Accept(context.Background(), demoID, decision()))
		}},
		{"at boot", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.stageWidened(t, grownStorage)
			r.crashAfterPointerSwap(t)
			_, err := r.ext.Process.Boot(context.Background())
			require.NoError(t, err)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			var seen []inflight.Marker
			r.guest.within = r.keepMarkers(t, &seen)

			tt.run(t, r)

			require.Equal(t, []inflight.Marker{{IDs: []domainextension.ID{demoID}}}, seen)
			after, err := inflight.ReadMarker(r.state)
			require.NoError(t, err)
			require.Empty(t, after.IDs)
		})
	}
}

const gitID = domainextension.ID("git")

func TestBoot(t *testing.T) {
	blamedExits := strings.Repeat(time.Now().UTC().Format(time.RFC3339Nano)+" demo\n", 3)
	tests := []struct {
		name  string
		exits string
		want  []domainextension.ID
	}{
		{"blames nobody after a clean history", "", nil},
		{"blames the extension three exits have in common", blamedExits, []domainextension.ID{demoID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.recordExits(t, tt.exits)

			blamed, err := r.ext.Process.Boot(context.Background())

			require.NoError(t, err)
			require.Equal(t, tt.want, blamed)
		})
	}
}

func TestBoot_GivesLegacyRecordsAnInstallID(t *testing.T) {
	r := newRig(t)
	r.install(t)
	legacy := r.held(t)
	legacy.InstallID = ""
	require.NoError(t, r.records.Save(context.Background(), *legacy))

	_, err := r.ext.Process.Boot(context.Background())

	require.NoError(t, err)
	require.NotEmpty(t, r.held(t).InstallID)
}

func gitPackage(
	t *testing.T,
	version string,
	edit func(manifest string) string,
) []byte {
	t.Helper()
	asGit := func(manifest string) string {
		return edit(strings.NewReplacer("id: demo\n", "id: git\n", "demo.changed", "git.changed").Replace(manifest))
	}
	bytes, err := os.ReadFile(packageAt(t, version, asGit))
	require.NoError(t, err)
	return bytes
}

func gitAlone(
	pkg []byte,
) domainbundle.Bundle {
	if pkg == nil {
		return nil
	}
	return domainbundle.Bundle{{ID: gitID, OnAtStart: true, Package: pkg}}
}

func (r *rig) bootGit(
	t *testing.T,
	version string,
	edit func(manifest string) string,
) {
	t.Helper()
	r.restart(t, gitPackage(t, version, edit))
	_, err := r.ext.Process.Boot(context.Background())
	require.NoError(t, err)
}

func (r *rig) gitGrants(
	t *testing.T,
) []registry.Grant {
	t.Helper()
	grants, err := r.ext.Grant.Grants(context.Background(), gitID)
	require.NoError(t, err)
	return grants
}

func TestBoot_InstallsTheBundledGitOnAFreshHome(t *testing.T) {
	r := newRig(t)

	r.bootGit(t, "1.0.0", identity)

	held, err := r.reg.Records.Find(context.Background(), gitID)
	require.NoError(t, err)
	require.Equal(t, "1.0.0", held.Current.Version.String())
	require.Equal(t, "enabled", string(held.Desired))
	require.NotEqual(t, "off", string(held.State))
	grants := r.gitGrants(t)
	require.NotEmpty(t, grants)
	for _, item := range grants {
		require.Equal(t, "approved", string(item.State))
		require.Equal(t, "install", string(item.Basis))
	}
}

func TestBoot_WithoutABundledPackageInstallsNothing(t *testing.T) {
	r := newRig(t)

	_, err := r.ext.Process.Boot(context.Background())

	require.NoError(t, err)
	held, err := r.reg.Records.Find(context.Background(), gitID)
	require.NoError(t, err)
	require.Nil(t, held)
}

type restartCase struct {
	name        string
	first       string
	firstEdit   func(manifest string) string
	change      func(t *testing.T, r *rig)
	second      string
	wantVersion string
	check       func(t *testing.T, r *rig)
}

func nothingChanged(
	t *testing.T,
	r *rig,
) {
	t.Helper()
}

func revokeFirstGrant(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	require.NoError(t, r.ext.Grant.Revoke(context.Background(), r.gitGrants(t)[0].ID(), registry.Decision{Client: "user"}))
}

func turnGitOff(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	require.NoError(t, r.reg.Powering.Disable(context.Background(), gitID))
}

func requireGrantState(
	want string,
) func(t *testing.T, r *rig) {
	return func(
		t *testing.T,
		r *rig,
	) {
		t.Helper()
		require.Equal(t, want, string(r.gitGrants(t)[0].State))
	}
}

func requireRecordState(
	want string,
) func(t *testing.T, r *rig) {
	return func(
		t *testing.T,
		r *rig,
	) {
		t.Helper()
		held, err := r.reg.Records.Find(context.Background(), gitID)
		require.NoError(t, err)
		require.Equal(t, want, string(held.State))
	}
}

func requireAdopted(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	held, err := r.reg.Records.Find(context.Background(), gitID)
	require.NoError(t, err)
	require.NotNil(t, held.Previous)
	require.NotEqual(t, held.Previous.Digest, held.Current.Digest)
	manifest, err := os.ReadFile(filepath.Join(r.home, string(gitID), "1.0.0", "crowbar.extension.yaml"))
	require.NoError(t, err)
	require.NotContains(t, string(manifest), "Demo Two")
}

func TestBoot_BundledGitAcrossRestarts(t *testing.T) {
	tests := []restartCase{
		{name: "the same version leaves the install untouched", first: "1.0.0", firstEdit: identity, change: revokeFirstGrant, second: "1.0.0", wantVersion: "1.0.0", check: requireGrantState("revoked")},
		{name: "another build of the same version replaces the install", first: "1.0.0", firstEdit: renamed, change: nothingChanged, second: "1.0.0", wantVersion: "1.0.0", check: requireAdopted},
		{name: "a higher version moves forward and stays approved", first: "1.0.0", firstEdit: identity, change: nothingChanged, second: "1.1.0", wantVersion: "1.1.0", check: requireGrantState("approved")},
		{name: "a higher version keeps it off when it was turned off", first: "1.0.0", firstEdit: identity, change: turnGitOff, second: "1.1.0", wantVersion: "1.1.0", check: requireRecordState("off")},
		{name: "a binary with older storage than the install needs a newer Crowbar", first: "1.1.0", firstEdit: grownStorage, change: nothingChanged, second: "1.0.0", wantVersion: "1.0.0", check: requireRecordState("needs-newer-crowbar")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.bootGit(t, tt.first, tt.firstEdit)
			tt.change(t, r)

			r.bootGit(t, tt.second, identity)

			held, err := r.reg.Records.Find(context.Background(), gitID)
			require.NoError(t, err)
			require.Equal(t, tt.wantVersion, held.Current.Version.String())
			tt.check(t, r)
		})
	}
}

func TestBoot_ABundledPackageThatFailsDoesNotStopTheEngine(t *testing.T) {
	r := newRig(t)
	r.restart(t, []byte("not a package"))

	_, err := r.ext.Process.Boot(context.Background())

	require.NoError(t, err)
	held, findErr := r.reg.Records.Find(context.Background(), gitID)
	require.NoError(t, findErr)
	require.NotNil(t, held)
	require.True(t, held.Bundled)
	require.Equal(t, "queue-failed", string(held.State))
	require.Equal(t, "disabled", string(held.Desired))
	require.Contains(t, held.Reason, "bundled: install git")
}

func TestBoot_AFailingSeedLeavesAnInstalledGitAlone(t *testing.T) {
	r := newRig(t)
	r.bootGit(t, "1.0.0", identity)
	r.restart(t, []byte("not a package"))

	_, err := r.ext.Process.Boot(context.Background())

	require.NoError(t, err)
	held, findErr := r.reg.Records.Find(context.Background(), gitID)
	require.NoError(t, findErr)
	require.Equal(t, "1.0.0", held.Current.Version.String())
	require.Equal(t, "enabled", string(held.Desired))
	require.Empty(t, held.Reason)
	require.True(t, r.ext.Registry.On(gitID))
	require.Contains(t, r.listedReason(t, gitID), "bundled: install git")
}

func TestBoot_RepairsWhatACutShortStartLeft(t *testing.T) {
	r := newRig(t)
	git := filepath.Join(r.home, string(gitID))
	served := filepath.Join(git, "1.0.0")
	require.NoError(t, os.MkdirAll(filepath.Join(git, ".unpack-x"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(git, ".unpack-x", "half"), []byte("h"), 0o600))
	require.NoError(t, os.MkdirAll(served, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(served, "crowbar.extension.yaml"), nil, 0o600))

	r.bootGit(t, "1.0.0", identity)

	manifest, err := os.ReadFile(filepath.Join(served, "crowbar.extension.yaml"))
	require.NoError(t, err)
	require.Contains(t, string(manifest), "id: git")
	entries, err := os.ReadDir(git)
	require.NoError(t, err)
	for _, entry := range entries {
		require.NotContains(t, entry.Name(), ".unpack-")
	}
}

func TestBoot_ALeftoverItCannotRemoveDoesNotFailTheBoot(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	r := newRig(t)
	held := filepath.Join(r.home, "stuck")
	require.NoError(t, os.MkdirAll(filepath.Join(held, ".unpack-x", "half"), 0o700))
	require.NoError(t, os.Chmod(held, 0o500))
	t.Cleanup(func() { require.NoError(t, os.Chmod(held, 0o700)) })

	r.bootGit(t, "1.0.0", identity)

	require.DirExists(t, filepath.Join(r.home, string(gitID), "1.0.0"))
}

type diskFull struct{}

func (diskFull) Error() string { return "database or disk is full (13)" }

func (diskFull) Code() int { return 13 }

func (r *rig) refuseEveryWrite(
	t *testing.T,
) {
	t.Helper()
	records, ok := r.records.(*memory[registry.Record, domainextension.ID])
	require.True(t, ok)
	books, ok := r.books.(*memory[registry.Book, domainextension.ID])
	require.True(t, ok)
	records.refuse, books.refuse, r.rules.refuse, r.emits.refuse = diskFull{}, diskFull{}, diskFull{}, diskFull{}
	keys, ok := r.ports.Stores.Idempotency.(*memory[record.Idempotency, string])
	require.True(t, ok)
	moves, ok := r.ports.Stores.Migration.(*memory[record.Migration, string])
	require.True(t, ok)
	keys.refuse, moves.refuse = diskFull{}, diskFull{}
	require.NoError(t, r.db.Exec("PRAGMA query_only = ON").Error)
	for _, dir := range []string{r.home, filepath.Join(r.home, string(gitID)), r.state.Name()} {
		require.NoError(t, os.Chmod(dir, 0o500))
		t.Cleanup(func() { require.NoError(t, os.Chmod(dir, 0o700)) })
	}
}

type refusedStart struct {
	name  string
	exits string
}

func TestBoot_StartsWithGitOnWhenEveryWriteIsRefused(t *testing.T) {
	testutil.RequirePermissionEnforcement(t)
	exits := time.Now().UTC().Format(time.RFC3339Nano) + " demo\n"
	tests := []refusedStart{
		{name: "after a clean run"},
		{name: "after a run that did not end cleanly", exits: exits},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt refusedStart) run(
	t *testing.T,
) {
	r := newRig(t)
	pkg := gitPackage(t, "1.0.0", identity)
	r.restart(t, pkg)
	_, err := r.ext.Process.Boot(context.Background())
	require.NoError(t, err)
	r.recordExits(t, tt.exits)
	require.NoError(t, r.ext.Process.Shutdown(context.Background()))
	if tt.exits != "" {
		require.NoError(t, inflight.WriteMarker(r.state, inflight.Marker{}))
	}
	r.restart(t, pkg)
	r.refuseEveryWrite(t)

	_, err = r.ext.Process.Boot(context.Background())

	require.NoError(t, err)
	entries := r.reg.Cataloguing.Contributions().Entries
	require.Len(t, entries, 1)
	require.Equal(t, gitID.String(), entries[0].ID)
}

func TestBoot_ReinstallsNothingForTheSameVersion(t *testing.T) {
	r := newRig(t)
	pkg := gitPackage(t, "1.0.0", identity)
	r.restart(t, pkg)
	_, err := r.ext.Process.Boot(context.Background())
	require.NoError(t, err)
	manifest := filepath.Join(r.home, string(gitID), "1.0.0", "crowbar.extension.yaml")
	before, err := os.Stat(manifest)
	require.NoError(t, err)

	r.restart(t, pkg)
	_, err = r.ext.Process.Boot(context.Background())
	require.NoError(t, err)

	after, err := os.Stat(manifest)
	require.NoError(t, err)
	require.True(t, os.SameFile(before, after))
	require.Equal(t, before.ModTime(), after.ModTime())
}

func TestDrain(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"drops the instances and lets the next call start fresh ones", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			_, err := r.ext.Action.Action(t.Context(), demoID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")
			require.NoError(t, err)
			require.Equal(t, 1, r.guest.instances())

			require.NoError(t, r.ext.Process.Drain(t.Context(), demoID))
			_, err = r.ext.Action.Action(t.Context(), demoID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")

			require.NoError(t, err)
			require.Equal(t, 2, r.guest.instances())
		}},
		{"is a no-op for an extension that never ran", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)

			require.NoError(t, r.ext.Process.Drain(t.Context(), demoID))
			require.Zero(t, r.guest.instances())
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}

func TestShutdown(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)

	require.NoError(t, r.ext.Process.Shutdown(t.Context()))

	_, err := r.ext.Action.Action(t.Context(), demoID, "demo.act", event.UserOrigin(), inSpaceOne(), "{}")
	require.ErrorIs(t, err, fault.ErrUnavailable)
}

func TestShutdown_WritesTheCleanMarkBeforeTheDrainStarts(t *testing.T) {
	limits := broker.DefaultLimits()
	r := newRig(t)
	r.turnOn(t)
	require.NoError(t, r.callTimes(t, 1))
	proc, _ := r.hold(t)
	stopped := startStop(t, r, shutdownStop)

	r.clock.awaitArmed(t, limits.DrainWait)
	marker, err := inflight.ReadMarker(r.state)
	require.NoError(t, err)
	require.True(t, marker.Clean)

	r.clock.advance(limits.DrainWait)
	r.clock.awaitArmed(t, limits.Grace)
	r.clock.advance(limits.Grace)
	_, err = proc.Wait(t.Context())
	require.ErrorIs(t, err, fault.ErrCancelled)
	require.NoError(t, <-stopped)
}

func TestAccept_CallsWaitWhileTheUpdateIsBeingApplied(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.stageWidened(t, grownStorage)
	var refused error
	var once sync.Once
	r.guest.during = func() {
		once.Do(func() { refused = r.callTimes(t, 1) })
	}

	require.NoError(t, r.ext.Decision.Accept(context.Background(), demoID, decision()))

	require.ErrorContains(t, refused, "updating")
}

func TestUpdate_FailedMigrateSwapsBack(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.guest.migrated = witabi.Result[witabi.Unit, string]{Err: "bad schema", Failed: true}

	_, err := r.installAt(t, nextVersion, grownStorage)

	require.ErrorContains(t, err, "bad schema")
	held := r.held(t)
	require.Equal(t, demoVersion, held.Current.Version.String())
	require.Nil(t, held.Staged)
	require.Equal(t, 1, held.StorageVersion)
	require.NoDirExists(t, filepath.Join(r.home, string(demoID), nextVersion))
	require.NoError(t, r.callTimes(t, 1))
}

func TestAccept_FailedMigrateSwapsBack(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.stageWidened(t, grownStorage)
	r.guest.migrated = witabi.Result[witabi.Unit, string]{Err: "bad schema", Failed: true}

	err := r.ext.Decision.Accept(context.Background(), demoID, decision())

	require.ErrorContains(t, err, "bad schema")
	held := r.held(t)
	require.Equal(t, demoVersion, held.Current.Version.String())
	require.Nil(t, held.Staged)
	require.NoDirExists(t, filepath.Join(r.home, string(demoID), nextVersion))
}

func TestBoot_RemovesHalfWrittenQueueFiles(t *testing.T) {
	r := newRig(t)
	queue := filepath.Join(r.home, "incoming")
	require.NoError(t, os.MkdirAll(queue, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(queue, ".tmp-1"), []byte("x"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(queue, "a.crowbar-ext"), []byte("x"), 0o600))

	_, err := r.ext.Process.Boot(context.Background())

	require.NoError(t, err)
	require.NoFileExists(t, filepath.Join(queue, ".tmp-1"))
	require.FileExists(t, filepath.Join(queue, "a.crowbar-ext"))
}

type installStep struct {
	version string
	edit    func(manifest string) string
	want    domainextension.InstallResult
}

type installCase struct {
	name  string
	steps []installStep
}

func TestInstallSaysWhatItDid(t *testing.T) {
	first := installStep{version: demoVersion, edit: identity, want: domainextension.Installed}
	repeat := installStep{want: domainextension.AlreadyInstalled}
	tests := []installCase{
		{"a first install", []installStep{first}},
		{"the same package again", []installStep{first, repeat}},
		{"a higher version that applies", []installStep{first, {nextVersion, identity, domainextension.Updated}}},
		{"a higher version that asks for more", []installStep{first, {nextVersion, widened, domainextension.AwaitingReview}}},
		{"the staged version again", []installStep{
			first,
			{nextVersion, widened, domainextension.AwaitingReview},
			{want: domainextension.AwaitingReview},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (tt installCase) check(t *testing.T) {
	r := newRig(t)
	var path string
	for _, held := range tt.steps {
		if held.version != "" {
			path = packageAt(t, held.version, held.edit)
		}
		installed, result, err := r.ext.Package.Install(t.Context(), path)

		require.NoError(t, err)
		require.Equal(t, demoID, installed.ID)
		require.Equal(t, held.want, result)
	}
}

func asksForMore(
	manifest string,
) string {
	manifest = strings.Replace(manifest, "net: [example.org]", "net: [example.org, other.org]\n  - process: { tidy: { program: git, env: [] } }\n  - mcp", 1)
	return strings.Replace(manifest, "contributes:\n", "contributes:\n  tools:\n    - { name: tidy_up, description: \"Tidies.\", schema: tools/tidy_up.schema.json }\n", 1)
}

type waitingCase struct {
	name string
	on   bool
}

func TestWaitingListsOnlyWhatIsNew(t *testing.T) {
	tests := []waitingCase{
		{name: "for an extension that is off"},
		{name: "for one that is on", on: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func renamedAskingForMore(
	manifest string,
) string {
	return renamed(asksForMore(manifest))
}

func (tt waitingCase) check(t *testing.T) {
	r := newRig(t)
	r.install(t)
	if tt.on {
		require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))
	}
	none, found, err := r.ext.Decision.Waiting(t.Context(), demoID)
	require.NoError(t, err)
	require.False(t, found)
	require.Empty(t, none)
	_, err = r.installAt(t, nextVersion, renamedAskingForMore)
	require.NoError(t, err)

	waiting, found, err := r.ext.Decision.Waiting(t.Context(), demoID)

	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, nextVersion, waiting.Version)
	require.Equal(t, demoID.String(), waiting.Entry.ID)
	require.Equal(t, "Demo Two", waiting.Entry.Name)
	require.ElementsMatch(t, []string{"net:other.org", "process:tidy", "mcp"}, waiting.Grants)
	require.Equal(t, []string{"tidy"}, waiting.Commands)
	require.Equal(t, []string{"tidy_up"}, waiting.Tools)

	require.NoError(t, r.ext.Decision.Accept(t.Context(), demoID, decision()))

	_, found, err = r.ext.Decision.Waiting(t.Context(), demoID)
	require.NoError(t, err)
	require.False(t, found)
	require.Equal(t, tt.on, r.ext.Registry.On(demoID))
}

type durable struct {
	*rig
	entries entrystore.Store
	blobs   blob.Store
	handoff portstore.Keyed[record.Migration, string]
}

type diesAfterCommit struct {
	portstorage.Committer
}

func (d diesAfterCommit) Commit(
	ctx context.Context,
	owner domainextension.ID,
	changes changeset.Changes,
	transaction func(write func(native any) error) error,
) error {
	if err := d.Committer.Commit(ctx, owner, changes, transaction); err != nil {
		return err
	}
	runtime.Goexit()
	return nil
}

func newDurableRig(
	t *testing.T,
) (
	d *durable,
) {
	t.Helper()
	db, err := sqlite.OpenDB(filepath.Join(t.TempDir(), "extension.db"))
	require.NoError(t, err)
	content, err := contentblob.Open(filepath.Join(t.TempDir(), "content"), blob.Holds(db))
	require.NoError(t, err)
	d = &durable{rig: newRig(t)}
	d.entries, err = entrystore.New(db)
	require.NoError(t, err)
	d.blobs, err = blob.New(db, content, content)
	require.NoError(t, err)
	d.handoff, err = gormstore.NewFromDB[record.Migration, string](db)
	require.NoError(t, err)
	d.records, err = document.New(db, "registry_records", func(r registry.Record) domainextension.ID { return r.ID })
	require.NoError(t, err)
	d.books, err = document.New(db, "registry_books", func(b registry.Book) domainextension.ID { return b.Extension })
	require.NoError(t, err)
	d.ports.Stores.Migration = d.handoff
	d.ports.Storage = wire.StoragePorts{
		Entries: d.entries, Writes: d.entries, Batches: d.entries,
		Blobs: d.blobs, Puts: d.blobs, Usage: adapterextension.NewUsage(db),
		Commits: adapterextension.NewCommitter(d.blobs, func(owner domainextension.ID) any {
			return &record.Migration{Extension: owner.String()}
		}),
	}
	d.restart(t, nil)
	return d
}

type stored struct {
	entries map[string]domainstorage.Entry
	blobs   map[string]string
	handoff string
	storage int
	current string
}

func (d *durable) stored(
	ctx context.Context,
	t *testing.T,
) (
	now stored,
) {
	t.Helper()
	now = stored{entries: map[string]domainstorage.Entry{}, blobs: map[string]string{}}
	for _, key := range []string{"kept", "gone", "fresh", "batched"} {
		held, found, err := d.entries.Get(ctx, demoID, key)
		require.NoError(t, err)
		if found {
			now.entries[key] = held
		}
	}
	keys, err := d.blobs.ListBlobs(ctx, demoID, "")
	require.NoError(t, err)
	for _, key := range keys {
		data, _, getErr := d.blobs.GetBlob(ctx, demoID, key)
		require.NoError(t, getErr)
		now.blobs[key] = string(data)
	}
	kept, err := d.handoff.FindByKey(ctx, demoID.String())
	require.NoError(t, err)
	if kept != nil {
		now.handoff = string(kept.Entries)
	}
	installed, err := d.reg.Records.Find(ctx, demoID)
	require.NoError(t, err)
	now.storage = installed.StorageVersion
	now.current = installed.Current.Version.String()
	return now
}

func (d *durable) seed(
	t *testing.T,
) (
	before stored,
) {
	t.Helper()
	ctx := context.Background()
	d.turnOn(t)
	_, err := d.entries.Set(ctx, demoID, "kept", []byte("original"), nil)
	require.NoError(t, err)
	_, err = d.entries.Set(ctx, demoID, "gone", []byte("bye"), nil)
	require.NoError(t, err)
	require.NoError(t, d.blobs.PutBlob(ctx, demoID, "icon", []byte("old icon")))
	require.NoError(t, d.blobs.PutBlob(ctx, demoID, "old", []byte("legacy")))
	require.NoError(t, d.handoff.Save(ctx, record.Migration{Extension: demoID.String(), Entries: []byte("{}")}))
	return d.stored(context.Background(), t)
}

func (d *durable) rewrite(
	ctx context.Context,
	t *testing.T,
) {
	t.Helper()
	d.guest.mu.Lock()
	guestStorage := d.guest.hosts[len(d.guest.hosts)-1].Storage
	d.guest.mu.Unlock()
	one, two := uint64(1), uint64(2)
	written, err := guestStorage.Set(ctx, "kept", []byte("changed"), &one)
	require.NoError(t, err)
	require.Equal(t, uint64(2), written.Ok)
	stale, err := guestStorage.Set(ctx, "kept", []byte("stale"), &one)
	require.NoError(t, err)
	require.True(t, stale.Failed)
	_, err = guestStorage.Set(ctx, "kept", []byte("changed twice"), &two)
	require.NoError(t, err)
	_, err = guestStorage.Set(ctx, "fresh", []byte("new"), nil)
	require.NoError(t, err)
	_, err = guestStorage.Delete(ctx, "gone", nil)
	require.NoError(t, err)
	_, err = guestStorage.Batch(ctx, []witstorage.Op{witstorage.OpSet{Value: witabi.Tuple3[string, []uint8, *uint64]{F0: "batched", F1: []byte("b")}}})
	require.NoError(t, err)
	_, err = guestStorage.BlobPut(ctx, "icon", []byte("new icon"))
	require.NoError(t, err)
	_, err = guestStorage.BlobPut(ctx, "picture", []byte("pixels"))
	require.NoError(t, err)
	_, err = guestStorage.BlobDelete(ctx, "old")
	require.NoError(t, err)
}

func (d *durable) requireReadsItsWrites(
	ctx context.Context,
	t *testing.T,
) {
	t.Helper()
	d.guest.mu.Lock()
	guestStorage := d.guest.hosts[len(d.guest.hosts)-1].Storage
	d.guest.mu.Unlock()
	kept, err := guestStorage.Get(ctx, "kept")
	require.NoError(t, err)
	require.Equal(t, "changed twice", string(kept.Ok.Value))
	require.Equal(t, uint64(3), kept.Ok.Revision)
	gone, err := guestStorage.Get(ctx, "gone")
	require.NoError(t, err)
	require.Nil(t, gone.Ok)
	keys, err := guestStorage.List(ctx, "")
	require.NoError(t, err)
	require.Equal(t, []string{"batched", "fresh", "kept"}, keys.Ok)
	icon, err := guestStorage.BlobGet(ctx, "icon")
	require.NoError(t, err)
	require.Equal(t, "new icon", string(*icon.Ok))
	old, err := guestStorage.BlobGet(ctx, "old")
	require.NoError(t, err)
	require.Nil(t, old.Ok)
	blobs, err := guestStorage.BlobList(ctx, "")
	require.NoError(t, err)
	require.Equal(t, []string{"icon", "picture"}, blobs.Ok)
}

func migrated(
	before stored,
) (
	after stored,
) {
	return stored{
		entries: map[string]domainstorage.Entry{
			"kept":    {Value: []byte("changed twice"), Revision: 3},
			"fresh":   {Value: []byte("new"), Revision: 1},
			"batched": {Value: []byte("b"), Revision: 1},
		},
		blobs:   map[string]string{"icon": "new icon", "picture": "pixels"},
		storage: before.storage + 1,
		current: nextVersion,
	}
}

func TestMigrate_HoldsItsWritesUntilItReturns(t *testing.T) {
	d := newDurableRig(t)
	before := d.seed(t)
	var during stored
	d.guest.within = func(ctx context.Context) {
		d.rewrite(ctx, t)
		d.requireReadsItsWrites(ctx, t)
		during = d.stored(ctx, t)
	}

	_, err := d.installAt(t, nextVersion, grownStorage)

	require.NoError(t, err)
	require.Equal(t, before.entries, during.entries)
	require.Equal(t, before.blobs, during.blobs)
	require.Equal(t, before.handoff, during.handoff)
	require.Equal(t, before.storage, during.storage)
	require.Equal(t, migrated(before), d.stored(context.Background(), t))
}

type failureCase struct {
	name string
	fail func(d *durable, cancel context.CancelFunc)
}

func refusesMigrate(
	d *durable,
	_ context.CancelFunc,
) {
	d.guest.migrated = witabi.Result[witabi.Unit, string]{Err: "bad schema", Failed: true}
}

func trapsMigrate(
	d *durable,
	_ context.CancelFunc,
) {
	d.guest.trap = errors.New("unreachable")
}

func cancelsMigrate(
	_ *durable,
	cancel context.CancelFunc,
) {
	cancel()
}

func TestMigrate_AFailureLeavesStorageUntouched(t *testing.T) {
	tests := []failureCase{
		{"the guest returns an error", refusesMigrate},
		{"the guest traps", trapsMigrate},
		{"the call is cancelled", cancelsMigrate},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (c failureCase) check(t *testing.T) {
	d := newDurableRig(t)
	before := d.seed(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d.guest.within = func(inside context.Context) {
		d.rewrite(inside, t)
		c.fail(d, cancel)
	}

	_, _, err := d.ext.Package.Install(ctx, packageAt(t, nextVersion, grownStorage))

	require.Error(t, err)
	after := d.stored(context.Background(), t)
	require.Equal(t, before.entries, after.entries)
	require.Equal(t, before.blobs, after.blobs)
	require.Equal(t, before.handoff, after.handoff)
	require.Equal(t, before.storage, after.storage)
}

func (d *durable) dies(
	t *testing.T,
) {
	t.Helper()
	path := packageAt(t, nextVersion, grownStorage)
	died := make(chan struct{})
	go func() {
		defer close(died)
		_, _, err := d.ext.Package.Install(context.Background(), path)
		assert.Fail(t, "the engine did not die", err)
	}()
	<-died
	require.NoError(t, inflight.WriteMarker(d.state, inflight.Marker{Clean: true}))
}

type dyingCase struct {
	name      string
	committed bool
	blamed    bool
	migrates  int
	untouched bool
}

func TestMigrate_ADeathLeavesAllOrNothing(t *testing.T) {
	tests := []dyingCase{
		{name: "before the commit, blamed", blamed: true, untouched: true},
		{name: "before the commit, unblamed", migrates: 1},
		{name: "right after the commit", committed: true},
		{name: "right after the commit, blamed", committed: true, blamed: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (c dyingCase) die(
	t *testing.T,
	d *durable,
) {
	t.Helper()
	commits := d.ports.Storage.Commits
	dying := !c.committed
	d.guest.within = func(ctx context.Context) {
		d.rewrite(ctx, t)
		if dying {
			runtime.Goexit()
		}
	}
	if c.committed {
		d.ports.Storage.Commits = diesAfterCommit{commits}
		d.restart(t, nil)
	}
	d.dies(t)
	dying = false
	d.ports.Storage.Commits = commits
	d.restart(t, nil)
}

func (c dyingCase) check(t *testing.T) {
	d := newDurableRig(t)
	before := d.seed(t)
	c.die(t, d)
	if c.blamed {
		d.recordExits(t, strings.Repeat(time.Now().UTC().Format(time.RFC3339Nano)+" demo\n", 3))
	}
	calls := len(d.guest.called(migrateExit))

	_, err := d.ext.Process.Boot(context.Background())

	require.NoError(t, err)
	want := migrated(before)
	if c.untouched {
		want = before
	}
	require.Equal(t, want, d.stored(context.Background(), t))
	require.Len(t, d.guest.called(migrateExit), calls+c.migrates)
	require.Nil(t, d.held(t).Staged)
}

func TestWaitingReadsTheCurrentVersionAfterARestart(t *testing.T) {
	r := newRig(t)
	r.install(t)
	r.stageWidened(t, renamed)
	r.restart(t, nil)

	waiting, found, err := r.ext.Decision.Waiting(t.Context(), demoID)

	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "Demo", waiting.Current.Name)
	require.Equal(t, []string{"row.badges"}, waiting.Current.Contributions.Decorations)
	require.Equal(t, "Demo Two", waiting.Entry.Name)
}

func TestWaitingAnswersNothingWhileAnUpdateIsApplied(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	var found bool
	var failed error
	var once sync.Once
	r.guest.during = func() {
		once.Do(func() { _, found, failed = r.ext.Decision.Waiting(context.Background(), demoID) })
	}

	_, err := r.installAt(t, nextVersion, grownStorage)

	require.NoError(t, err)
	require.Len(t, r.guest.called(migrateExit), 1)
	require.NoError(t, failed)
	require.False(t, found)
}

func TestWaitingAnswersNothingWhenTheStagedPackageIsGone(t *testing.T) {
	r := newRig(t)
	r.install(t)
	r.stageWidened(t, identity)
	require.NoError(t, os.RemoveAll(filepath.Join(r.home, string(demoID), nextVersion)))

	_, found, err := r.ext.Decision.Waiting(t.Context(), demoID)

	require.NoError(t, err)
	require.False(t, found)
}

func TestWaitingSurvivesARemovalWhileItReads(t *testing.T) {
	r := newRig(t)
	r.install(t)
	r.stageWidened(t, identity)
	books, ok := r.books.(*memory[registry.Book, domainextension.ID])
	require.True(t, ok)
	books.found = func() {
		books.found = nil
		require.NoError(t, r.records.Delete(context.Background(), demoID))
	}

	_, found, err := r.ext.Decision.Waiting(t.Context(), demoID)

	require.NoError(t, err)
	require.True(t, found)
}

func TestWaitingAnswersNothingWhenTheStagedManifestIsGone(t *testing.T) {
	r := newRig(t)
	r.install(t)
	r.stageWidened(t, identity)
	require.NoError(t, os.Remove(filepath.Join(r.home, string(demoID), nextVersion, "crowbar.extension.yaml")))

	_, found, err := r.ext.Decision.Waiting(t.Context(), demoID)

	require.NoError(t, err)
	require.False(t, found)
}

var errRetire = errors.New("retire refused")

type retirement struct {
	extension domainextension.ID
	dropped   []setting.Key
	retyped   []setting.Key
}

type settingRetirer struct {
	calls []retirement
	fail  error
}

func (s *settingRetirer) Retire(
	_ context.Context,
	id domainextension.ID,
	dropped []setting.Key,
	retyped []setting.Key,
) error {
	s.calls = append(s.calls, retirement{extension: id, dropped: dropped, retyped: retyped})
	return s.fail
}

const (
	declaredBefore = "contributes:\n  settings:\n" +
		"    - { key: demo.compact, section: Demo, title: Compact, type: boolean, default: false, scope: global }\n" +
		"    - { key: demo.gone, section: Demo, title: Gone, type: string, default: x, scope: space }\n" +
		"    - { key: demo.kept, section: Demo, title: Kept, type: string, default: x, scope: global }\n"
	declaredAfter = "contributes:\n  settings:\n" +
		"    - { key: demo.compact, section: Demo, title: Compact, type: string, default: dense, scope: global }\n" +
		"    - { key: demo.kept, section: Demo, title: Kept, type: string, default: y, scope: global }\n" +
		"    - { key: demo.added, section: Demo, title: Added, type: boolean, default: true, scope: global }\n"
)

func declaring(
	block string,
	edits ...func(manifest string) string,
) func(manifest string) string {
	return func(manifest string) string {
		for _, edit := range edits {
			manifest = edit(manifest)
		}
		return strings.Replace(manifest, "contributes:\n", block, 1)
	}
}

func retiredOnce() []retirement {
	return []retirement{{
		extension: demoID,
		dropped:   []setting.Key{"demo.gone"},
		retyped:   []setting.Key{"demo.compact"},
	}}
}

func (r *rig) installBefore(
	t *testing.T,
) {
	t.Helper()
	_, _, err := r.ext.Package.Install(t.Context(), packageAt(t, demoVersion, declaring(declaredBefore)))
	require.NoError(t, err)
}

func TestUpdateRetiresTheSettingsItNoLongerDeclares(t *testing.T) {
	r := newRig(t)
	r.installBefore(t)
	require.Empty(t, r.retirer.calls)

	_, err := r.installAt(t, nextVersion, declaring(declaredAfter))

	require.NoError(t, err)
	require.Equal(t, retiredOnce(), r.retirer.calls)
}

func TestAcceptRetiresOnlyWhenTheUpdateIsApplied(t *testing.T) {
	r := newRig(t)
	r.installBefore(t)
	_, err := r.installAt(t, nextVersion, declaring(declaredAfter, widened))
	require.NoError(t, err)
	require.Empty(t, r.retirer.calls)

	require.NoError(t, r.ext.Decision.Accept(t.Context(), demoID, decision()))

	require.Equal(t, retiredOnce(), r.retirer.calls)
}

func TestAFailedMigrationRetiresNothing(t *testing.T) {
	r := newRig(t)
	r.installBefore(t)
	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))
	r.guest.migrated = witabi.Result[witabi.Unit, string]{Err: "bad schema", Failed: true}

	_, err := r.installAt(t, nextVersion, declaring(declaredAfter, grownStorage))

	require.ErrorContains(t, err, "bad schema")
	require.Empty(t, r.retirer.calls)
}

func TestARefusedRetirementKeepsTheUpdateUnaccepted(t *testing.T) {
	r := newRig(t)
	r.installBefore(t)
	r.retirer.fail = errRetire

	_, err := r.installAt(t, nextVersion, declaring(declaredAfter))

	require.ErrorIs(t, err, errRetire)
	held := r.held(t)
	require.Equal(t, demoVersion, held.Current.Version.String())
	require.NotNil(t, held.Staged)

	r.retirer.fail = nil
	_, err = r.ext.Process.Boot(t.Context())
	require.NoError(t, err)
	require.Equal(t, nextVersion, r.held(t).Current.Version.String())
}

type bootCase struct {
	name     string
	arrange  func(t *testing.T, r *rig)
	declared bool
	live     bool
}

func (r *rig) turnOff(
	t *testing.T,
) {
	t.Helper()
	require.NoError(t, r.ext.Power.Disable(t.Context(), demoID))
}

func turnedOn(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.turnOn(t)
}

func turnedOff(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.turnOn(t)
	r.turnOff(t)
}

func blamedBySafeMode(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.turnOn(t)
	r.recordExits(t, strings.Repeat(time.Now().UTC().Format(time.RFC3339Nano)+" demo\n", 3))
}

func uninstalling(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.install(t)
	require.NoError(t, r.ext.Package.BeginRemoval(t.Context(), demoID))
}

func needsNewer(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.turnOn(t)
	held := r.held(t)
	held.State = "needs-newer-crowbar"
	require.NoError(t, r.records.Save(t.Context(), *held))
}

func damaged(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.turnOn(t)
	require.NoError(t, os.RemoveAll(filepath.Join(r.home, string(demoID), demoVersion)))
}

func TestBoot_DeclaresWhatIsInstalledAndMakesTheEnabledLive(t *testing.T) {
	tests := []bootCase{
		{name: "an enabled one is live", arrange: turnedOn, declared: true, live: true},
		{name: "a disabled one is declared only", arrange: turnedOff, declared: true},
		{name: "a blamed one is declared only", arrange: blamedBySafeMode, declared: true},
		{name: "one being uninstalled is declared only", arrange: uninstalling, declared: true},
		{name: "one needing a newer Crowbar is declared only", arrange: needsNewer, declared: true},
		{name: "an unreadable one keeps its record", arrange: damaged},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (c bootCase) check(t *testing.T) {
	r := newRig(t)
	c.arrange(t, r)
	before, err := r.books.FindByKey(t.Context(), demoID)
	require.NoError(t, err)
	installed := r.held(t).Current
	r.restart(t, nil)
	timers := extension.RecordTimers(t, r.ext)
	compiled, opened := r.guest.compiles, r.guest.instances()

	_, err = r.ext.Process.Boot(t.Context())

	require.NoError(t, err)
	entry, declared := r.reg.Records.Entry(demoID)
	require.Equal(t, c.declared, declared)
	require.Equal(t, c.live, r.ext.Registry.On(demoID))
	require.Equal(t, c.live, slices.Contains(timers.Events(), "register demo"))
	require.Equal(t, compiled, r.guest.compiles)
	require.Equal(t, opened, r.guest.instances())
	require.Equal(t, installed, r.held(t).Current)
	after, err := r.books.FindByKey(t.Context(), demoID)
	require.NoError(t, err)
	require.Equal(t, before, after)
	if declared {
		require.Equal(t, "Demo", entry.Name)
		return
	}
	listed, err := registry.NewRecordList(r.reg).List(t.Context())
	require.NoError(t, err)
	require.Len(t, listed, 1)
	require.Contains(t, listed[0].Reason, "cannot be read")
}

func TestBoot_AnUnreadableExtensionDoesNotStopTheOthers(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.restart(t, gitPackage(t, "1.0.0", identity))
	require.NoError(t, os.RemoveAll(filepath.Join(r.home, string(demoID), demoVersion)))
	timers := extension.RecordTimers(t, r.ext)

	_, err := r.ext.Process.Boot(t.Context())

	require.NoError(t, err)
	require.True(t, r.ext.Registry.On(gitID))
	require.False(t, r.ext.Registry.On(demoID))
	require.Contains(t, timers.Events(), "register git")
}

func TestBoot_TheBundledGitRetiresTheSettingsItNoLongerDeclares(t *testing.T) {
	r := newRig(t)
	forGit := func(block string) func(manifest string) string {
		return declaring(strings.ReplaceAll(block, "demo.", "git."))
	}
	r.bootGit(t, "1.0.0", forGit(declaredBefore))
	require.Empty(t, r.retirer.calls)

	r.bootGit(t, "1.1.0", forGit(declaredAfter))

	require.Equal(t, []retirement{{
		extension: gitID,
		dropped:   []setting.Key{"git.gone"},
		retyped:   []setting.Key{"git.compact"},
	}}, r.retirer.calls)
}

func TestBoot_ARefusedRetirementKeepsTheBundledGitAtItsVersion(t *testing.T) {
	r := newRig(t)
	forGit := func(block string) func(manifest string) string {
		return declaring(strings.ReplaceAll(block, "demo.", "git."))
	}
	r.bootGit(t, "1.0.0", forGit(declaredBefore))
	r.retirer.fail = errRetire
	r.restart(t, gitPackage(t, "1.1.0", forGit(declaredAfter)))

	_, err := r.ext.Process.Boot(t.Context())

	require.NoError(t, err)
	held, err := r.reg.Records.Find(t.Context(), gitID)
	require.NoError(t, err)
	require.Equal(t, "1.0.0", held.Current.Version.String())
	require.True(t, r.ext.Registry.On(gitID))
	require.Contains(t, r.listedReason(t, gitID), errRetire.Error())
}

func TestBoot_AnOlderOrNeedsNewerBundledGitRetiresNothing(t *testing.T) {
	before := strings.ReplaceAll(declaredBefore, "demo.", "git.")
	after := strings.ReplaceAll(declaredAfter, "demo.", "git.")
	tests := []struct {
		name   string
		first  string
		before func(manifest string) string
		second string
		after  func(manifest string) string
	}{
		{name: "an older engine", first: "1.1.0", before: declaring(before), second: "1.0.0", after: declaring(after)},
		{name: "older storage", first: "1.0.0", before: declaring(before, grownStorage), second: "1.1.0", after: declaring(after)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.bootGit(t, tt.first, tt.before)

			r.bootGit(t, tt.second, tt.after)

			require.Empty(t, r.retirer.calls)
		})
	}
}

func TestBoot_ADamagedOldBundledGitDoesNotBlockTheNewOne(t *testing.T) {
	r := newRig(t)
	r.bootGit(t, "1.0.0", identity)
	require.NoError(t, os.Remove(filepath.Join(r.home, string(gitID), "1.0.0", "crowbar.extension.yaml")))

	r.bootGit(t, "1.1.0", identity)

	held, err := r.reg.Records.Find(t.Context(), gitID)
	require.NoError(t, err)
	require.Equal(t, "1.1.0", held.Current.Version.String())
	require.True(t, r.ext.Registry.On(gitID))
}

func TestWaitingAnswersNothingWhenTheCurrentVersionCannotBeRead(t *testing.T) {
	r := newRig(t)
	r.install(t)
	r.stageWidened(t, identity)
	require.NoError(t, os.WriteFile(filepath.Join(r.home, string(demoID), demoVersion, "crowbar.extension.yaml"), []byte("{"), 0o600))

	waiting, found, err := r.ext.Decision.Waiting(t.Context(), demoID)

	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, demoID.String(), waiting.Current.ID)
	require.Empty(t, waiting.Current.Name)
}

func migratedFrom(
	r *rig,
) (
	from []any,
) {
	for _, held := range r.guest.called(migrateExit) {
		from = append(from, held.args...)
	}
	return from
}

func (r *rig) heldGit(
	t *testing.T,
) *registry.Record {
	t.Helper()
	held, err := r.reg.Records.Find(context.Background(), gitID)
	require.NoError(t, err)
	return held
}

func (r *rig) listedReason(
	t *testing.T,
	id domainextension.ID,
) string {
	t.Helper()
	listed, err := r.reg.Records.List(context.Background())
	require.NoError(t, err)
	index := slices.IndexFunc(listed, func(held *registry.Record) bool { return held.ID == id })
	require.GreaterOrEqual(t, index, 0)
	return listed[index].Reason
}

func badSchema() witabi.Result[witabi.Unit, string] {
	return witabi.Result[witabi.Unit, string]{Err: "bad schema", Failed: true}
}

func TestInstall_LeavesTheStorageUnmigrated(t *testing.T) {
	r := newRig(t)

	r.install(t)

	require.Zero(t, r.held(t).StorageVersion)
	require.Empty(t, migratedFrom(r))
}

func TestEnable_MigratesAFirstInstallOnce(t *testing.T) {
	r := newRig(t)
	r.install(t)
	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))

	require.NoError(t, r.ext.Power.Disable(t.Context(), demoID))
	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))

	require.Equal(t, []any{uint32(0)}, migratedFrom(r))
	require.Equal(t, 1, r.held(t).StorageVersion)
}

func TestEnable_AFailedFirstMigrationLeavesItOff(t *testing.T) {
	r := newRig(t)
	r.install(t)
	r.guest.migrated = badSchema()

	err := r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"})

	require.ErrorContains(t, err, "bad schema")
	require.False(t, r.ext.Registry.On(demoID))
	require.Equal(t, "disabled", string(r.held(t).Desired))
	require.Zero(t, r.held(t).StorageVersion)
	require.Contains(t, r.listedReason(t, demoID), "bad schema")

	r.guest.migrated = witabi.Result[witabi.Unit, string]{}
	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))
	require.Equal(t, 1, r.held(t).StorageVersion)
}

func TestEnable_NoOtherCallRunsWhileItMigrates(t *testing.T) {
	r := newRig(t)
	r.install(t)
	var refused error
	var once sync.Once
	r.guest.during = func() {
		once.Do(func() { refused = r.callTimes(t, 1) })
	}

	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))

	require.ErrorContains(t, refused, "updating")
}

func TestBoot_MigratesBundledGitOnTheFirstStartOnly(t *testing.T) {
	r := newRig(t)

	r.bootGit(t, "1.0.0", identity)

	require.Equal(t, []any{uint32(0)}, migratedFrom(r))
	require.Equal(t, 1, r.heldGit(t).StorageVersion)

	r.bootGit(t, "1.0.0", identity)

	require.Len(t, r.guest.called(migrateExit), 1)
}

func TestBoot_AFailedFirstMigrationIsTriedAgainAtTheNextStart(t *testing.T) {
	r := newRig(t)
	r.guest.migrated = badSchema()
	r.restart(t, gitPackage(t, "1.0.0", identity))

	_, err := r.ext.Process.Boot(context.Background())

	require.NoError(t, err)
	require.False(t, r.ext.Registry.On(gitID))
	require.Zero(t, r.heldGit(t).StorageVersion)
	require.Equal(t, "enabled", string(r.heldGit(t).Desired))
	require.Contains(t, r.listedReason(t, gitID), "bad schema")

	r.guest.migrated = witabi.Result[witabi.Unit, string]{}
	r.bootGit(t, "1.0.0", identity)

	require.True(t, r.ext.Registry.On(gitID))
	require.Equal(t, 1, r.heldGit(t).StorageVersion)
	require.Equal(t, []any{uint32(0), uint32(0)}, migratedFrom(r))
}

func TestEnable_MigratesBundledGitThatWasOffWhenItsStorageGrew(t *testing.T) {
	r := newRig(t)
	r.bootGit(t, "1.0.0", identity)
	turnGitOff(t, r)

	r.bootGit(t, "1.1.0", grownStorage)

	require.Len(t, r.guest.called(migrateExit), 1)
	require.NoError(t, r.ext.Power.Enable(t.Context(), gitID, registry.Decision{Client: "local"}))
	require.Equal(t, []any{uint32(0), uint32(1)}, migratedFrom(r))
	require.Equal(t, 2, r.heldGit(t).StorageVersion)
}

func TestBoot_ABundledUpdateMigratesFromTheStoredVersion(t *testing.T) {
	r := newRig(t)
	r.bootGit(t, "1.0.0", identity)

	r.bootGit(t, "1.1.0", grownStorage)

	require.Equal(t, []any{uint32(0), uint32(1)}, migratedFrom(r))
	require.Equal(t, "1.1.0", r.heldGit(t).Current.Version.String())
	require.Nil(t, r.heldGit(t).Staged)
	require.Equal(t, 2, r.heldGit(t).StorageVersion)
	require.True(t, r.ext.Registry.On(gitID))
	require.Empty(t, r.listedReason(t, gitID))
}

func TestBoot_AFailedBundledUpdateKeepsThePreviousVersionRunning(t *testing.T) {
	r := newRig(t)
	r.bootGit(t, "1.0.0", identity)
	r.guest.migrated = badSchema()
	r.restart(t, gitPackage(t, "1.1.0", grownStorage))

	_, err := r.ext.Process.Boot(context.Background())

	require.NoError(t, err)
	require.True(t, r.ext.Registry.On(gitID))
	require.Contains(t, r.listedReason(t, gitID), "bad schema")
	require.Equal(t, "1.0.0", r.heldGit(t).Current.Version.String())
	require.Nil(t, r.heldGit(t).Staged)
	require.Equal(t, 1, r.heldGit(t).StorageVersion)
	require.NoDirExists(t, filepath.Join(r.home, string(gitID), "1.1.0"))
}

func TestUpdate_AnExtensionThatIsOffDoesNotMigrate(t *testing.T) {
	r := newRig(t)
	r.install(t)

	updated, err := r.installAt(t, nextVersion, grownStorage)

	require.NoError(t, err)
	require.Equal(t, nextVersion, updated.Current.Version.String())
	require.Zero(t, updated.StorageVersion)
	require.Empty(t, migratedFrom(r))
}

func TestBoot_ADeathInTheFirstMigrationLeavesItToTheNextStart(t *testing.T) {
	r := newRig(t)
	r.guest.within = func(context.Context) { runtime.Goexit() }
	r.restart(t, gitPackage(t, "1.0.0", identity))
	died := make(chan struct{})
	go func() {
		defer close(died)
		_, err := r.ext.Process.Boot(context.Background())
		assert.Fail(t, "the engine did not die", err)
	}()
	<-died
	require.Zero(t, r.heldGit(t).StorageVersion)
	require.NoError(t, inflight.WriteMarker(r.state, inflight.Marker{Clean: true}))
	r.guest.within = nil

	r.bootGit(t, "1.0.0", identity)
	r.bootGit(t, "1.0.0", identity)

	require.Equal(t, []any{uint32(0), uint32(0)}, migratedFrom(r))
	require.Equal(t, 1, r.heldGit(t).StorageVersion)
}

func (r *rig) breakManifest(
	t *testing.T,
	version string,
) {
	t.Helper()
	path := filepath.Join(r.home, string(demoID), version, "crowbar.extension.yaml")
	require.NoError(t, os.Chmod(path, 0o600))
	require.NoError(t, os.WriteFile(path, []byte("manifest: ["), 0o600))
}

func TestAccept_AnUpdateRepairsAVersionThatCannotBeRead(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.stageWidened(t, identity)
	r.breakManifest(t, demoVersion)

	require.NoError(t, r.ext.Decision.Accept(t.Context(), demoID, decision()))

	require.Equal(t, nextVersion, r.held(t).Current.Version.String())
	require.Nil(t, r.held(t).Staged)
}

func TestInstall_AnUpdateRepairsAVersionThatCannotBeRead(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.breakManifest(t, demoVersion)

	updated, err := r.installAt(t, nextVersion, identity)

	require.NoError(t, err)
	require.Equal(t, nextVersion, updated.Current.Version.String())
	require.Empty(t, r.retirer.calls)
}

func TestUpdate_AFailingCloseAfterTheMigrationCommittedIsNotAFailure(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	r.guest.closeErr = errors.New("instance would not close")

	updated, err := r.installAt(t, nextVersion, grownStorage)

	require.NoError(t, err)
	require.Equal(t, nextVersion, updated.Current.Version.String())
	require.Equal(t, 2, updated.StorageVersion)
	require.Nil(t, updated.Staged)
}

func TestEnable_ASecondTurnOnDuringTheMigrationIsNotToldItWorked(t *testing.T) {
	r := newRig(t)
	r.install(t)
	r.guest.migrated = badSchema()
	var second error
	var once sync.Once
	r.guest.during = func() {
		once.Do(func() {
			second = r.ext.Power.Enable(context.Background(), demoID, registry.Decision{Client: "local"})
		})
	}

	require.Error(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))

	require.ErrorContains(t, second, "already being applied")
	require.Contains(t, r.listedReason(t, demoID), "bad schema")
}

func TestInstall_AnUpdateDuringAMigrationIsRefusedAndLeavesNothingStaged(t *testing.T) {
	r := newRig(t)
	r.install(t)
	update := packageAt(t, nextVersion, identity)
	var refused error
	var once sync.Once
	r.guest.during = func() {
		once.Do(func() { _, _, refused = r.ext.Package.Install(context.Background(), update) })
	}

	require.NoError(t, r.ext.Power.Enable(t.Context(), demoID, registry.Decision{Client: "local"}))

	require.ErrorContains(t, refused, "already being applied")
	require.Nil(t, r.held(t).Staged)
	_, _, err := r.ext.Package.Install(t.Context(), update)
	require.NoError(t, err)
	require.Equal(t, nextVersion, r.held(t).Current.Version.String())
}

func TestInstall_AnUpdateStartsAnExtensionThatShouldBeOnAndIsNot(t *testing.T) {
	cases := []struct {
		name string
		edit func(manifest string) string
	}{
		{"with the same storage", identity},
		{"with grown storage", grownStorage},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.restart(t, nil)

			_, err := r.installAt(t, nextVersion, tt.edit)

			require.NoError(t, err)
			require.True(t, r.ext.Registry.On(demoID))
		})
	}
}

type updateActivationCase struct {
	name    string
	prepare func(t *testing.T, r *rig)
	update  func(t *testing.T, r *rig)
	want    []courier.Errand
}

func (tt updateActivationCase) check(t *testing.T) {
	r := newRig(t)
	tt.prepare(t, r)
	r.ext.Space.SpaceOpened(spaceOne)
	r.ext.Space.SpaceOpened(spaceTwo)
	errands := extension.RecordErrands(t, r.ext)

	tt.update(t, r)

	require.ElementsMatch(t, tt.want, errands.Sent)
}

func liveDemo(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.turnOn(t)
}

func updatesTo(
	edit func(manifest string) string,
) func(t *testing.T, r *rig) {
	return func(
		t *testing.T,
		r *rig,
	) {
		t.Helper()
		_, err := r.installAt(t, nextVersion, edit)
		require.NoError(t, err)
	}
}

func accepts(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	require.NoError(t, r.ext.Decision.Accept(t.Context(), demoID, decision()))
}

func liveDemoWithAStagedUpdate(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.turnOn(t)
	r.stageWidened(t, identity)
}

func wantedOnButNotStarted(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.turnOn(t)
	r.restart(t, nil)
}

func installedButOff(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.install(t)
}

func stagesForReview(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	r.stageWidened(t, identity)
}

func TestRegression_AnAppliedUpdateTellsALiveExtensionItIsActiveAgain(t *testing.T) {
	tests := []updateActivationCase{
		{name: "installed over a live one", prepare: liveDemo, update: updatesTo(identity), want: activationsIn(spaceOne, spaceTwo)},
		{name: "accepted over a live one", prepare: liveDemoWithAStagedUpdate, update: accepts, want: activationsIn(spaceOne, spaceTwo)},
		{name: "starting one that should be on and is not", prepare: wantedOnButNotStarted, update: updatesTo(identity), want: activationsIn(spaceOne, spaceTwo)},
		{name: "one that is off", prepare: installedButOff, update: updatesTo(identity)},
		{name: "one still waiting for review", prepare: liveDemo, update: stagesForReview},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func installsGrownStorage(
	t *testing.T,
	r *rig,
) error {
	t.Helper()
	_, err := r.installAt(t, nextVersion, grownStorage)
	return err
}

func acceptsGrownStorage(
	t *testing.T,
	r *rig,
) error {
	t.Helper()
	r.stageWidened(t, grownStorage)
	return r.ext.Decision.Accept(t.Context(), demoID, decision())
}

func TestRegression_AFailedUpdateNeitherActivatesNorEmptiesWhatIsShown(t *testing.T) {
	tests := []struct {
		name   string
		update func(t *testing.T, r *rig) error
	}{
		{"installed", installsGrownStorage},
		{"accepted", acceptsGrownStorage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.ext.Space.SpaceOpened(spaceOne)
			errands := extension.RecordErrands(t, r.ext)
			r.report(t)
			shown := r.ext.Registry.Facts(demoID)
			r.guest.migrated = badSchema()

			err := tt.update(t, r)

			require.ErrorContains(t, err, "bad schema")
			require.Empty(t, errands.Sent)
			require.Equal(t, shown, r.ext.Registry.Facts(demoID))
			require.NotZero(t, shown)
		})
	}
}

const lanternID = domainextension.ID("lantern")

func lanternPackage(
	t *testing.T,
	version string,
	edit func(manifest string) string,
) []byte {
	t.Helper()
	asLantern := func(manifest string) string {
		return edit(strings.NewReplacer("id: demo\n", "id: lantern\n", "demo.changed", "lantern.changed").Replace(manifest))
	}
	bytes, err := os.ReadFile(packageAt(t, version, asLantern))
	require.NoError(t, err)
	return bytes
}

func gitAndLantern(
	git []byte,
	lantern []byte,
) domainbundle.Bundle {
	return domainbundle.Bundle{
		{ID: gitID, OnAtStart: true, Package: git},
		{ID: lanternID, Package: lantern},
	}
}

func (r *rig) bootCarrying(
	t *testing.T,
	carried domainbundle.Bundle,
) {
	t.Helper()
	r.restartWith(t, carried)
	_, err := r.ext.Process.Boot(t.Context())
	require.NoError(t, err)
}

func (r *rig) listed(
	t *testing.T,
) []*registry.Record {
	t.Helper()
	listed, err := r.reg.Records.List(t.Context())
	require.NoError(t, err)
	return listed
}

func (r *rig) found(
	t *testing.T,
	id domainextension.ID,
) *registry.Record {
	t.Helper()
	held, err := r.reg.Records.Find(t.Context(), id)
	require.NoError(t, err)
	require.NotNil(t, held)
	return held
}

func (r *rig) lanternGrants(
	t *testing.T,
) (
	states map[registry.Capability]string,
) {
	t.Helper()
	grants, err := r.ext.Grant.Grants(t.Context(), lanternID)
	require.NoError(t, err)
	states = map[registry.Capability]string{}
	for _, item := range grants {
		states[item.Capability] = string(item.State)
	}
	return states
}

func TestBoot_AnExtensionThatIsOffFromTheStart(t *testing.T) {
	r := newRig(t)
	git := gitPackage(t, "1.0.0", identity)
	first := gitAndLantern(git, lanternPackage(t, "1.0.0", identity))
	second := gitAndLantern(git, lanternPackage(t, "2.0.0", widened))

	r.bootCarrying(t, first)

	listed := r.listed(t)
	require.Len(t, listed, 2)
	require.Equal(t, []domainextension.ID{gitID, lanternID}, []domainextension.ID{listed[0].ID, listed[1].ID})
	require.True(t, listed[0].Bundled)
	require.True(t, listed[1].Bundled)
	require.True(t, r.ext.Registry.On(gitID))
	require.False(t, r.ext.Registry.On(lanternID))
	require.Equal(t, map[registry.Capability]string{"net:example.org": "needs-approval"}, r.lanternGrants(t))
	require.ErrorIs(t, r.ext.Package.BeginRemoval(t.Context(), lanternID), registry.ErrBundled)

	require.NoError(t, r.ext.Power.Enable(t.Context(), lanternID, decision()))
	require.True(t, r.ext.Registry.On(lanternID))
	require.ErrorIs(t, r.ext.Package.BeginRemoval(t.Context(), lanternID), registry.ErrBundled)

	r.bootCarrying(t, first)
	require.True(t, r.ext.Registry.On(lanternID))
	require.Equal(t, map[registry.Capability]string{"net:example.org": "approved"}, r.lanternGrants(t))

	for range 2 {
		r.bootCarrying(t, second)
		held := r.found(t, lanternID)
		require.Equal(t, "1.0.0", held.Current.Version.String())
		require.NotNil(t, held.Staged)
		require.Equal(t, "2.0.0", held.Staged.Version.String())
		require.True(t, r.ext.Registry.On(lanternID))
		require.Equal(t, map[registry.Capability]string{"net:example.org": "approved"}, r.lanternGrants(t))
	}
	waiting, found, err := r.ext.Decision.Waiting(t.Context(), lanternID)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "2.0.0", waiting.Version)
	require.Equal(t, []string{"net:other.org"}, waiting.Grants)

	require.NoError(t, r.ext.Decision.Accept(t.Context(), lanternID, decision()))
	r.bootCarrying(t, second)

	held := r.found(t, lanternID)
	require.Equal(t, "2.0.0", held.Current.Version.String())
	require.Nil(t, held.Staged)
	require.True(t, held.Bundled)
	require.True(t, r.ext.Registry.On(lanternID))
	require.Equal(t, map[registry.Capability]string{"net:example.org": "approved", "net:other.org": "approved"}, r.lanternGrants(t))
}

func TestBoot_AnUpdateThatAsksNothingMoreNeedsNobody(t *testing.T) {
	r := newRig(t)
	git := gitPackage(t, "1.0.0", identity)
	r.bootCarrying(t, gitAndLantern(git, lanternPackage(t, "1.0.0", identity)))

	r.bootCarrying(t, gitAndLantern(git, lanternPackage(t, "2.0.0", identity)))

	held := r.found(t, lanternID)
	require.Equal(t, "2.0.0", held.Current.Version.String())
	require.Nil(t, held.Staged)
	require.False(t, r.ext.Registry.On(lanternID))
}

func TestBoot_ABrokenOneLeavesTheOthersToStart(t *testing.T) {
	broken := []byte("not a package")
	git := gitPackage(t, "1.0.0", identity)
	lantern := lanternPackage(t, "1.0.0", identity)
	tests := []struct {
		name    string
		carried domainbundle.Bundle
		broken  domainextension.ID
		sound   domainextension.ID
	}{
		{name: "the one that is off", carried: gitAndLantern(git, broken), broken: lanternID, sound: gitID},
		{name: "the one that is on", carried: gitAndLantern(broken, lantern), broken: gitID, sound: lanternID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)

			r.bootCarrying(t, tt.carried)

			failed := r.found(t, tt.broken)
			require.Equal(t, "queue-failed", string(failed.State))
			require.True(t, failed.Bundled)
			require.Contains(t, r.listedReason(t, tt.broken), "install "+tt.broken.String())
			require.NoError(t, r.ext.Power.Enable(t.Context(), tt.sound, decision()))
			require.True(t, r.ext.Registry.On(tt.sound))
		})
	}
}

func TestInstall_RefusesTheIDOfOneThatComesWithCrowbar(t *testing.T) {
	r := newRig(t)
	r.bootCarrying(t, gitAndLantern(gitPackage(t, "1.0.0", identity), lanternPackage(t, "1.0.0", identity)))
	path := filepath.Join(t.TempDir(), "lantern-2.0.0.crowbar-ext")
	require.NoError(t, os.WriteFile(path, lanternPackage(t, "2.0.0", identity), 0o600))

	_, _, err := r.ext.Package.Install(t.Context(), path)

	require.ErrorContains(t, err, "comes with Crowbar")
	require.Equal(t, "1.0.0", r.found(t, lanternID).Current.Version.String())
}

func (r *rig) asWrittenBeforeTheMark(
	t *testing.T,
	pkg []byte,
) (
	written registry.Record,
	book registry.Book,
) {
	t.Helper()
	for file, row := range map[string]any{"record.json": &written, "book.json": &book} {
		body, err := os.ReadFile(filepath.Join("testdata", "home-before-bundled-mark", file))
		require.NoError(t, err)
		require.NoError(t, json.Unmarshal(body, row))
	}
	sum := sha256.Sum256(pkg)
	written.Current.Digest = hex.EncodeToString(sum[:])
	require.NoError(t, r.records.Save(t.Context(), written))
	require.NoError(t, r.books.Save(t.Context(), book))
	return written, book
}

func TestBoot_AnExistingHomeGetsTheMarkThoughGitDidNotChange(t *testing.T) {
	r := newRig(t)
	pkg := gitPackage(t, "1.0.0", identity)
	r.bootGit(t, "1.0.0", identity)
	written, book := r.asWrittenBeforeTheMark(t, pkg)
	require.False(t, written.Bundled)
	migrations := len(r.guest.called(migrateExit))
	r.restart(t, pkg)

	_, err := r.ext.Process.Boot(t.Context())

	require.NoError(t, err)
	written.Bundled = true
	require.Equal(t, written, *r.found(t, gitID))
	kept, err := r.ext.Grant.Grants(t.Context(), gitID)
	require.NoError(t, err)
	require.Equal(t, book.Grants, kept)
	require.Len(t, r.guest.called(migrateExit), migrations)
	require.True(t, r.ext.Registry.On(gitID))
	require.NoError(t, r.ext.Power.Disable(t.Context(), gitID))
	require.ErrorIs(t, r.ext.Package.BeginRemoval(t.Context(), gitID), registry.ErrBundled)
}

func TestBoot_AnExistingHomeGetsTheMarkThoughGitCannotBeSeeded(t *testing.T) {
	r := newRig(t)
	r.bootGit(t, "1.0.0", identity)
	r.asWrittenBeforeTheMark(t, gitPackage(t, "1.0.0", identity))

	r.bootCarrying(t, gitAlone([]byte("not a package")))

	require.True(t, r.found(t, gitID).Bundled)
}

func TestAccept_AnUpdateOfOneNeverTurnedOnLeavesItOff(t *testing.T) {
	r := newRig(t)
	git := gitPackage(t, "1.0.0", identity)
	r.bootCarrying(t, gitAndLantern(git, lanternPackage(t, "1.0.0", identity)))
	second := gitAndLantern(git, lanternPackage(t, "2.0.0", widened))
	r.bootCarrying(t, second)

	require.NoError(t, r.ext.Decision.Accept(t.Context(), lanternID, decision()))
	r.bootCarrying(t, second)

	held := r.found(t, lanternID)
	require.Equal(t, "2.0.0", held.Current.Version.String())
	require.Nil(t, held.Staged)
	require.False(t, r.ext.Registry.On(lanternID))
}

func TestBoot_SomebodysOwnExtensionUnderTheIDStaysTheirs(t *testing.T) {
	r := newRig(t)
	git := gitPackage(t, "1.0.0", identity)
	r.bootCarrying(t, gitAlone(git))
	path := filepath.Join(t.TempDir(), "lantern-1.0.0.crowbar-ext")
	require.NoError(t, os.WriteFile(path, lanternPackage(t, "1.0.0", renamed), 0o600))
	_, _, err := r.ext.Package.Install(t.Context(), path)
	require.NoError(t, err)
	require.NoError(t, r.ext.Power.Enable(t.Context(), lanternID, decision()))
	require.NoError(t, r.reg.Accepting.IdentifyAll(t.Context()))
	theirs := *r.found(t, lanternID)
	manifest := filepath.Join(r.home, "lantern", "1.0.0", "crowbar.extension.yaml")
	before, err := os.ReadFile(manifest)
	require.NoError(t, err)

	r.bootCarrying(t, gitAndLantern(git, lanternPackage(t, "1.0.0", widened)))

	require.Equal(t, theirs, *r.found(t, lanternID))
	after, err := os.ReadFile(manifest)
	require.NoError(t, err)
	require.Equal(t, before, after)
	require.True(t, r.ext.Registry.On(lanternID))
	require.Equal(t, map[registry.Capability]string{"net:example.org": "approved"}, r.lanternGrants(t))
	require.Contains(t, r.listedReason(t, lanternID), "installed under this id")
	require.NoError(t, r.ext.Power.Disable(t.Context(), lanternID))
	require.NoError(t, r.ext.Package.BeginRemoval(t.Context(), lanternID))
}

func TestBoot_OneNoLongerCarriedIsAnOrdinaryExtension(t *testing.T) {
	r := newRig(t)
	git := gitPackage(t, "1.0.0", identity)
	both := gitAndLantern(git, lanternPackage(t, "1.0.0", identity))
	r.bootCarrying(t, both)

	r.bootCarrying(t, gitAlone(git))

	require.False(t, r.found(t, lanternID).Bundled)
	require.True(t, r.found(t, gitID).Bundled)
	r.bootCarrying(t, both)
	require.True(t, r.found(t, lanternID).Bundled, "untouched, it comes with Crowbar again")
	r.bootCarrying(t, gitAlone(git))
	require.NoError(t, r.ext.Package.BeginRemoval(t.Context(), lanternID))
}

func TestBoot_WhatItBroughtCannotBeUninstalledThoughTheMarkWasNeverWritten(t *testing.T) {
	r := newRig(t)
	pkg := gitPackage(t, "1.0.0", identity)
	r.bootGit(t, "1.0.0", identity)
	r.asWrittenBeforeTheMark(t, pkg)
	r.restart(t, pkg)
	records, ok := r.records.(*memory[registry.Record, domainextension.ID])
	require.True(t, ok)
	records.refuse = diskFull{}
	_, err := r.ext.Process.Boot(t.Context())
	require.NoError(t, err)
	records.refuse = nil

	require.NoError(t, r.ext.Power.Disable(t.Context(), gitID))
	require.ErrorIs(t, r.ext.Package.BeginRemoval(t.Context(), gitID), registry.ErrBundled)
	require.True(t, r.found(t, gitID).Bundled)
}
