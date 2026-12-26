package race_test

import (
	"context"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/build"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/race"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/command"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
)

const realWindow = 10 * time.Minute

func TestStorageRace(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		mode    string
		wantErr error
	}{
		{name: "one write wins, the other conflicts and no update is lost"},
		{name: "both writes accepted over one revision", mode: "lost-update", wantErr: race.ErrRaceLostUpdate},
		{name: "every write refused", mode: "both-refused", wantErr: race.ErrRaceNoWinner},
		{name: "a loser that fails without naming a conflict", mode: "mislabelled", wantErr: race.ErrRaceRefusal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, sess := crowbar.CasesSession(t, tt.mode)
			write := session.Action{ID: "stored.write", Origin: session.OriginUser}
			read := session.Action{ID: "stored.revision", Origin: session.OriginUser}
			err := race.StorageRace(ctx, sess, crowbar.CasesSubject("sample"), write, read)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestStorageRaceOnARealEngine(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), realWindow)
	t.Cleanup(cancel)
	binary := filepath.Join(t.TempDir(), "crowbar")
	builder := exec.CommandContext(ctx, "go", "build", "-tags", "noEmbed testhooks", "-o", binary, "./cmd/crowbar")
	builder.Dir = filepath.Join("..", "..", "..")
	output, err := builder.CombinedOutput()
	require.NoError(t, err, string(output))
	pack, err := build.New(command.ExecRun).Build(ctx, filepath.Join("..", "testdata", "workflow"), t.TempDir())
	require.NoError(t, err)
	subj, err := manifest.LoadSubject(pack)
	require.NoError(t, err)
	sess, err := session.Open(ctx, config.Config{Binary: binary, Package: pack, HomeEnv: crowbar.HomeEnvName}, crowbar.ShortDir(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close(context.WithoutCancel(ctx))) })
	write := session.Action{ID: "workflow.cas", Origin: session.OriginUser}
	read := session.Action{ID: "workflow.revision", Origin: session.OriginUser}
	require.NoError(t, race.StorageRace(ctx, sess, subj, write, read))
}

func TestMain(m *testing.M) {
	crowbar.Main(m)
}
