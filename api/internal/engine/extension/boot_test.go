package extension_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const gitID = domain.ExtensionID("git")

func TestBoot(t *testing.T) {
	blamedExits := strings.Repeat(time.Now().UTC().Format(time.RFC3339Nano)+" demo\n", 3)
	tests := []struct {
		name  string
		exits string
		want  []domain.ExtensionID
	}{
		{"blames nobody after a clean history", "", nil},
		{"blames the extension three exits have in common", blamedExits, []domain.ExtensionID{demoID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.recordExits(t, tt.exits)

			blamed, err := r.ext.Boot(context.Background())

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
	r.records.items[demoID] = *legacy

	_, err := r.ext.Boot(context.Background())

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

func (r *rig) bootGit(
	t *testing.T,
	version string,
	edit func(manifest string) string,
) {
	t.Helper()
	r.restart(t, gitPackage(t, version, edit))
	_, err := r.ext.Boot(context.Background())
	require.NoError(t, err)
}

func (r *rig) gitGrants(
	t *testing.T,
) []registry.Grant {
	t.Helper()
	grants, err := r.ext.Grants(context.Background(), gitID)
	require.NoError(t, err)
	return grants
}

func TestBoot_InstallsTheBundledGitOnAFreshHome(t *testing.T) {
	r := newRig(t)

	r.bootGit(t, "1.0.0", identity)

	held, err := r.reg.Find(context.Background(), gitID)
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

	_, err := r.ext.Boot(context.Background())

	require.NoError(t, err)
	held, err := r.reg.Find(context.Background(), gitID)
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
	require.NoError(t, r.ext.Revoke(context.Background(), r.gitGrants(t)[0].ID(), registry.Decision{Client: "user"}))
}

func turnGitOff(
	t *testing.T,
	r *rig,
) {
	t.Helper()
	require.NoError(t, r.reg.Disable(context.Background(), gitID))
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
		held, err := r.reg.Find(context.Background(), gitID)
		require.NoError(t, err)
		require.Equal(t, want, string(held.State))
	}
}

func TestBoot_BundledGitAcrossRestarts(t *testing.T) {
	tests := []restartCase{
		{name: "the same version leaves the install untouched", first: "1.0.0", firstEdit: identity, change: revokeFirstGrant, second: "1.0.0", wantVersion: "1.0.0", check: requireGrantState("revoked")},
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

			held, err := r.reg.Find(context.Background(), gitID)
			require.NoError(t, err)
			require.Equal(t, tt.wantVersion, held.Current.Version.String())
			tt.check(t, r)
		})
	}
}

func TestBoot_ABundledPackageThatFailsDoesNotStopTheEngine(t *testing.T) {
	r := newRig(t)
	r.restart(t, []byte("not a package"))

	_, err := r.ext.Boot(context.Background())

	require.Error(t, err)
	held, findErr := r.reg.Find(context.Background(), gitID)
	require.NoError(t, findErr)
	require.NotNil(t, held)
	require.Equal(t, "queue-failed", string(held.State))
	require.Equal(t, "disabled", string(held.Desired))
	require.Contains(t, held.Reason, "bundled: install")
}

func TestBoot_AFailingSeedLeavesAnInstalledGitAlone(t *testing.T) {
	r := newRig(t)
	r.bootGit(t, "1.0.0", identity)
	r.restart(t, []byte("not a package"))

	_, err := r.ext.Boot(context.Background())

	require.Error(t, err)
	held, findErr := r.reg.Find(context.Background(), gitID)
	require.NoError(t, findErr)
	require.Equal(t, "1.0.0", held.Current.Version.String())
	require.Equal(t, "enabled", string(held.Desired))
	require.Empty(t, held.Reason)
}

func TestBoot_ReinstallsNothingForTheSameVersion(t *testing.T) {
	r := newRig(t)
	r.bootGit(t, "1.0.0", identity)
	marker := filepath.Join(r.home, string(gitID), "1.0.0", "installed-once")
	require.NoError(t, os.WriteFile(marker, []byte("x"), 0o600))

	r.bootGit(t, "1.0.0", identity)

	require.FileExists(t, marker)
}
