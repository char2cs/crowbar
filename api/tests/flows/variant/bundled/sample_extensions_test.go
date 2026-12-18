package bundled_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/bundled"
	"github.com/char2cs/crowbar/api/tests/flows/variant/internal/liverig"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

type copyBuilder struct {
	guests []string
}

func (b *copyBuilder) Build(
	_ context.Context,
	guest string,
	out string,
) (
	string,
	error,
) {
	b.guests = append(b.guests, filepath.Base(guest))
	built := filepath.Join(out, filepath.Base(guest)+"-1.0.0.crowbar-ext")
	return built, os.WriteFile(built, []byte("package"), 0o600)
}

func TestBuildSamplesNamesEachPackageAfterItsFixtureFile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "extensions")
	builder := &copyBuilder{}
	require.NoError(t, bundled.BuildSamples(context.Background(), builder.Build, "guests", out))
	require.Equal(t, []string{"workflow", "provider", "consumer"}, builder.guests)
	entries, err := os.ReadDir(out)
	require.NoError(t, err)
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	require.Equal(t, []string{"consumer.crowbar-ext", "forge.crowbar-ext", "sample.crowbar-ext"}, names)
}

func TestNeedsSamplesOnlyForJobsGivingTheSampleExtension(t *testing.T) {
	plain := liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady)
	sample := liverig.LiveJob(kind.SurfaceAPI, condition.VariantSteady, arrange.Fixture{Extension: "sample"})
	require.False(t, bundled.NeedsSamples([]verdict.Job{plain}))
	require.True(t, bundled.NeedsSamples([]verdict.Job{plain, sample}))
}
