package extkit_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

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
