package thread_test

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func TestThreadViewCarriesRecordAndRuntimeFacts(t *testing.T) {
	pinned := agent.Thread{
		ID: threadID, SpaceID: spaceID, Title: "Fix", ProviderID: "claude",
		PermissionLevel: "ask", PermissionLevelExplicit: true, Surface: "chat",
	}
	tests := []struct {
		name     string
		snapshot agent.ThreadSnapshot
		want     []string
		absent   []string
	}{
		{
			"record fields",
			agent.ThreadSnapshot{Record: pinned},
			[]string{`"title":"Fix"`, `"activeProviderId":"claude"`, `"permissionLevel":"ask"`, `"surface":"chat"`},
			[]string{`"liveRunnerId":"r1"`, "workspace", "repoId", "chatType"},
		},
		{
			"live runner replaces the provider",
			liveSnapshot(pinned),
			[]string{`"liveRunnerId":"r1"`, `"activeProviderId":"codex"`, `"terminalSessionId":"attached"`, `"launchModel":"m"`},
			nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFake()
			fake.snapshots[threadID] = tt.snapshot

			rec := serve(t, newEngine(t, fake), http.MethodGet, "/"+threadID, "")

			require.Equal(t, http.StatusOK, rec.Code)
			requireFragments(t, rec.Body.String(), tt.want, tt.absent)
		})
	}
}

func attachRunner(
	snapshot *agent.ThreadSnapshot,
	fields map[string]string,
) {
	live := reflect.ValueOf(&snapshot.Live).Elem()
	runner := reflect.New(live.Type().Elem())
	for name, value := range fields {
		runner.Elem().FieldByName(name).SetString(value)
	}
	live.Set(runner)
}

func liveSnapshot(
	record agent.Thread,
) (
	snapshot agent.ThreadSnapshot,
) {
	snapshot = agent.ThreadSnapshot{Record: record, AttachedSessionID: "attached"}
	attachRunner(&snapshot, map[string]string{"ID": "r1", "ProviderID": "codex", "LaunchModel": "m"})
	return snapshot
}

func requireFragments(
	t *testing.T,
	body string,
	present []string,
	absent []string,
) {
	t.Helper()
	for _, fragment := range present {
		require.Contains(t, body, fragment)
	}
	for _, fragment := range absent {
		require.NotContains(t, body, fragment)
	}
}
