package shipped_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/variant/desk"
	"github.com/char2cs/crowbar/api/tests/flows/variant/shipped"
)

func TestPairedHostLeavesWhatTheShippedAppLeaves(t *testing.T) {
	app, old := pairing(t, oldHost{status: http.StatusOK, body: `{"data":{"token":"secret","clientId":"c1"}}`})
	require.NoError(t, shipped.PairedHost(context.Background(), resolver{}, app, old))
	hosts, err := os.ReadFile(filepath.Join(app.Crowbar, "shell", "hosts.json"))
	require.NoError(t, err)
	require.JSONEq(t, `{"version":1,"hosts":[{"id":"paired-before-update","endpoint":"127.0.0.1:4000"}]}`, string(hosts))
	notes, err := os.ReadFile(filepath.Join(app.Crowbar, "shell", "host-notes.json"))
	require.NoError(t, err)
	seeded, err := desk.KeyringSeed(app)
	require.NoError(t, err)
	require.Contains(t, seeded, `"token":"secret"`)
	require.Contains(t, string(notes), `"clientId":"c1"`)
	sum := sha256.Sum256([]byte("der"))
	require.Contains(t, string(notes), hex.EncodeToString(sum[:]))
}
