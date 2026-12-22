package extension_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/setting"
	witabi "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/abi"
)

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
