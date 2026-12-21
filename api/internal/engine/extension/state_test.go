package extension_test

import (
	"context"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	extensionuse "github.com/char2cs/crowbar/api/internal/app/usecase/extension/power"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/fault"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/health"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

var (
	_ extensionlife.CommandPower   = extension.Extension(nil)
	_ extensionlife.ReconcilePower = extension.Extension(nil)
	_ extensionuse.Switcher        = extension.Extension(nil)
)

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
			r.ext.SpaceOpened(spaceOne)
			r.ext.SpaceOpened(spaceTwo)

			require.NoError(t, r.ext.Enable(context.Background(), demoID))

			events := r.guest.called("on-event")
			require.Len(t, events, 2)
			require.Equal(t, "extension.activated", events[0].args[1])
		}},
		{"waits for the first call when no space is open", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)

			require.NoError(t, r.ext.Enable(context.Background(), demoID))

			require.Empty(t, r.guest.called("on-event"))
			require.Zero(t, r.guest.instances())
		}},
		{"is idempotent when already on", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)

			require.NoError(t, r.ext.Enable(context.Background(), demoID))
		}},
		{"refuses an extension that is not installed", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			require.ErrorIs(t, r.ext.Enable(context.Background(), "absent"), fault.ErrNotFound)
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
			require.NoError(t, r.ext.Disable(context.Background(), demoID))

			_, err := r.ext.Action(context.Background(), demoID, "act", origin.User(), shape.CallContext{}, "{}")

			require.ErrorIs(t, err, fault.ErrUnavailable)
			require.ErrorContains(t, err, "demo is off")
		}},
		{"clears the ignore patterns of its folders", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)

			require.NoError(t, r.ext.Disable(context.Background(), demoID))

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
			waitID := r.ext.Pending(demoID, 1<<40, []byte(`{}`), "topic")

			require.NoError(t, r.ext.Disable(context.Background(), demoID))

			require.ErrorIs(t, r.ext.Complete(demoID, waitID, []byte(`{}`)), fault.ErrInvalid)
		}},
		{"drops its tools", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			require.NoError(t, r.ext.Disable(context.Background(), demoID))

			require.Empty(t, r.ext.Tools(demoID))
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

	r.ext.Restart(demoID)

	status, err := r.ext.Status(demoID)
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
	listed, err := r.ext.Grants(context.Background(), demoID)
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

			listed, err := r.ext.Grants(t.Context(), demoID)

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

			require.Error(t, r.ext.Approve(t.Context(), "demo:process:nothing", decision()))
		}},
		{"refuses to revoke a grant that does not exist", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.install(t)

			require.Error(t, r.ext.Revoke(t.Context(), "demo:process:nothing", decision()))
		}},
		{"drops the running instances of the extension when a grant is revoked", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			r.turnOn(t)
			_, err := r.ext.Action(t.Context(), demoID, "demo.act", origin.User(), inSpaceOne(), "{}")
			require.NoError(t, err)
			grantID := firstGrant(t, r)
			require.NoError(t, r.ext.Approve(t.Context(), grantID, decision()))

			require.NoError(t, r.ext.Revoke(t.Context(), grantID, decision()))

			_, err = r.ext.Action(t.Context(), demoID, "demo.act", origin.User(), inSpaceOne(), "{}")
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

var _ extui.Bundles = extension.Extension(nil)

func TestBundlesOpen(t *testing.T) {
	r := newRig(t)
	r.install(t)

	file, err := r.ext.Open(demoID, "index.html")

	require.NoError(t, err)
	content, err := io.ReadAll(file)
	require.NoError(t, err)
	require.NoError(t, file.Close())
	assert.Equal(t, "<html></html>", string(content))
}

func TestBundlesOpenRefusesAnEscapingPath(t *testing.T) {
	r := newRig(t)
	r.install(t)

	_, err := r.ext.Open(demoID, "../crowbar.extension.yaml")

	require.ErrorIs(t, err, fault.ErrInvalid)
}

func TestBundlesUIDigest(t *testing.T) {
	r := newRig(t)
	r.install(t)

	digest, err := r.ext.UIDigest(demoID)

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
	_, err := r.ext.Install(context.Background(), packageAt(t, demoVersion, edit))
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

			assert.Equal(t, tt.wantInstalled, r.ext.Installed())
			assert.Equal(t, tt.wantSettings, r.ext.Settings(demoID))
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

			require.Equal(t, tt.want, r.ext.SafeMode())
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
	_, err := r.ext.Boot(context.Background())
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

			status, err := r.ext.Status(demoID)

			require.NoError(t, err)
			status.P50, status.P95 = 0, 0
			require.Equal(t, tt.want, status)
		})
	}
}

func TestStatus_LatencyIsReportedAfterCalls(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	_, err := r.ext.Action(context.Background(), demoID, "demo.act", origin.User(), inSpaceOne(), "{}")
	require.NoError(t, err)

	status, err := r.ext.Status(demoID)

	require.NoError(t, err)
	require.GreaterOrEqual(t, status.P95, status.P50)
	require.Positive(t, status.P95)
}

func TestImportPorts_EveryImportIsBound(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	_, err := r.ext.Action(context.Background(), demoID, "demo.act", origin.User(), inSpaceOne(), "{}")
	require.NoError(t, err)
	require.Len(t, r.guest.hosts, 1)
	imports := reflect.ValueOf(r.guest.hosts[0])

	for i := range imports.NumField() {
		t.Run(imports.Type().Field(i).Name, func(t *testing.T) {
			require.False(t, imports.Field(i).IsNil())
		})
	}
}
