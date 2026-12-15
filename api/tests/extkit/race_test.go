package extkit_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

const realWindow = 10 * time.Minute

func (e *casesEngine) stored(
	w http.ResponseWriter,
	r *http.Request,
	id string,
	values json.RawMessage,
) {
	var write struct {
		IfRevision uint64 `json:"if-revision"`
	}
	_ = json.Unmarshal(values, &write)
	e.mu.Lock()
	defer e.mu.Unlock()
	switch {
	case id == "stored.revision":
		e.send(map[string]string{"value": strconv.FormatUint(e.revision, 10)})(w, r)
	case e.mode == "lost-update":
		e.revision = write.IfRevision + 1
		e.send(map[string]string{"value": "written"})(w, r)
	case e.mode == "both-refused":
		e.fail(w, http.StatusConflict, "conflict", "conflict: current revision")
	case write.IfRevision != e.revision && e.mode == "mislabelled":
		e.fail(w, http.StatusInternalServerError, "failed", "boom")
	case write.IfRevision != e.revision:
		e.fail(w, http.StatusConflict, "conflict", "conflict: current revision")
	default:
		e.revision++
		e.send(map[string]string{"value": "written"})(w, r)
	}
}

func TestStorageRace(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		mode    string
		wantErr error
	}{
		{name: "one write wins, the other conflicts and no update is lost"},
		{name: "both writes accepted over one revision", mode: "lost-update", wantErr: extkit.ErrRaceLostUpdate},
		{name: "every write refused", mode: "both-refused", wantErr: extkit.ErrRaceNoWinner},
		{name: "a loser that fails without naming a conflict", mode: "mislabelled", wantErr: extkit.ErrRaceRefusal},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx, session := casesSession(t, tt.mode)
			write := extkit.HarnessAction{ID: "stored.write", Origin: extkit.OriginUser}
			read := extkit.HarnessAction{ID: "stored.revision", Origin: extkit.OriginUser}
			err := session.StorageRace(ctx, casesSubject("sample"), write, read)
			require.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestStorageRaceOnARealEngine(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), realWindow)
	t.Cleanup(cancel)
	binary := filepath.Join(t.TempDir(), "crowbar")
	build := exec.CommandContext(ctx, "go", "build", "-tags", "noEmbed testhooks", "-o", binary, "./cmd/crowbar")
	build.Dir = filepath.Join("..", "..")
	output, err := build.CombinedOutput()
	require.NoError(t, err, string(output))
	pack, err := extkit.NewHarnessBuilder(extkit.ExecRun).Build(ctx, filepath.Join("testdata", "workflow"), t.TempDir())
	require.NoError(t, err)
	subject, err := extkit.LoadSubject(pack)
	require.NoError(t, err)
	session, err := extkit.Open(ctx, extkit.HarnessConfig{Binary: binary, Package: pack, HomeEnv: homeEnvName}, shortDir(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, session.Close(context.WithoutCancel(ctx))) })
	write := extkit.HarnessAction{ID: "workflow.cas", Origin: extkit.OriginUser}
	read := extkit.HarnessAction{ID: "workflow.revision", Origin: extkit.OriginUser}
	require.NoError(t, session.StorageRace(ctx, subject, write, read))
}
