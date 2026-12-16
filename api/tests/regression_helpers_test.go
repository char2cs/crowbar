//go:build integration

package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/ledger"
	"github.com/char2cs/crowbar/api/internal/domain/stream"
	"github.com/char2cs/crowbar/api/tests/kit"
)

type topRow struct {
	id    string
	kind  string
	order int
}

func assertDense(t *testing.T, rows []topRow) {
	t.Helper()
	for i, r := range rows {
		assert.Equalf(t, i, r.order, "row %d (%s %s) must carry dense order", i, r.kind, r.id)
	}
}

func idsOf(rows []topRow) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.id)
	}
	return out
}

func topLevel(t *testing.T, h *harness, projectID, homeOwnerID string) []topRow {
	t.Helper()
	var rows []topRow
	var chats []struct {
		ID       string `json:"id"`
		ParentID string `json:"parentId"`
		Order    int    `json:"order"`
		Type     string `json:"type"`
	}
	h.get("/v0/projects/"+projectID+"/home/chats", &chats)
	for _, c := range chats {
		if c.ParentID != "" || c.ID == homeOwnerID {
			continue
		}
		rows = append(rows, topRow{id: c.ID, kind: "chat", order: c.Order})
	}
	var repos []struct {
		ID       string `json:"id"`
		FolderID string `json:"folderId"`
		Order    int    `json:"order"`
	}
	h.get("/v0/projects/"+projectID+"/repos", &repos)
	for _, r := range repos {
		if r.FolderID != "" {
			continue
		}
		rows = append(rows, topRow{id: r.ID, kind: "repo", order: r.Order})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].order < rows[j].order })
	return rows
}

func homeTopLevel(t *testing.T, h *harness, projectID, homeOwnerID string) []topRow {
	t.Helper()
	rows := topLevel(t, h, projectID, homeOwnerID)
	var folders []struct {
		ID       string `json:"id"`
		ParentID string `json:"parentId"`
		Order    int    `json:"order"`
	}
	h.get("/v0/projects/"+projectID+"/home/chats/folders", &folders)
	for _, f := range folders {
		if f.ParentID == "" {
			rows = append(rows, topRow{id: f.ID, kind: "folder", order: f.Order})
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].order < rows[j].order })
	return rows
}

func createHomeChatStub(t *testing.T, h *harness, projectID string) string {
	t.Helper()
	var created struct {
		ID string `json:"id"`
	}
	h.post("/v0/projects/"+projectID+"/home/chats", map[string]string{"provider": "promotestub"},
		http.StatusCreated, &created)
	require.NotEmpty(t, created.ID)
	h.QuiesceReactors()
	h.Quiesce()
	return created.ID
}

func createHomeChat(
	t *testing.T,
	h *harness,
	projectID string,
) string {
	t.Helper()
	var created struct {
		ID string `json:"id"`
	}
	h.post("/v0/projects/"+projectID+"/home/chats", map[string]string{"provider": "livestub"},
		http.StatusCreated, &created)
	require.NotEmpty(t, created.ID)
	h.Quiesce()
	return created.ID
}

func addSecondRepo(
	t *testing.T,
	h *harness,
	projectID string,
) string {
	t.Helper()
	reposWS := watchEntities(t, h, stream.KindRepo)
	id := addRepo(t, h, reposWS, projectID, gitRepoWithCommit(t))
	h.Quiesce()
	return id
}

func postChat(
	t *testing.T,
	h *harness,
	base string,
	body map[string]any,
) (int, string, string) {
	t.Helper()
	encoded, err := json.Marshal(body)
	require.NoError(t, err)
	req, err := http.NewRequest(http.MethodPost, h.url+base+"/chats", bytes.NewReader(encoded))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.server.Client().Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	var env struct {
		Success bool   `json:"success"`
		Error   string `json:"error"`
		Data    struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(raw, &env)
	if env.Error == "" && !env.Success {
		env.Error = string(raw)
	}
	return resp.StatusCode, env.Data.ID, env.Error
}

func workspaceRow(
	t *testing.T,
	h *harness,
	imported importedRepo,
	wsID string,
) workspaceDTO {
	t.Helper()
	var rows []workspaceDTO
	h.get(repoBase(imported)+"/workspaces", &rows)
	for _, w := range rows {
		if w.ID == wsID {
			return w
		}
	}
	require.Failf(t, "workspace missing", "GET /workspaces did not list %s", wsID)
	return workspaceDTO{}
}

func workspaceByID(t *testing.T, h *harness, imported importedRepo, wsID string) *workspaceDTO {
	t.Helper()
	var rows []workspaceDTO
	h.get(repoBase(imported)+"/workspaces", &rows)
	for i := range rows {
		if rows[i].ID == wsID {
			return &rows[i]
		}
	}
	return nil
}

func workspaceWorktreePath(
	t *testing.T,
	h *harness,
	imported importedRepo,
) string {
	t.Helper()
	ws, err := h.app.Repositories.Workspace.Get(t.Context(), imported.workspaceID)
	require.NoError(t, err, "read back the provisioned worktree path")
	require.NotEmpty(t, ws.WorktreePath,
		"a managed workspace must carry the worktree path its provisioner used")
	return ws.WorktreePath
}

func forkFromSidebar(t *testing.T, h *harness, imported importedRepo, parentID, branch string) (string, *workspaceDTO) {
	t.Helper()
	body := map[string]any{"provider": "promotestub", "parentId": parentID, "ownWorktree": true}
	if branch != "" {
		body["branch"] = branch
	}
	var created struct {
		ID string `json:"id"`
	}
	h.post(repoBase(imported)+"/chats", body, http.StatusCreated, &created)
	require.NotEmpty(t, created.ID)
	h.QuiesceReactors()
	h.Quiesce()
	detail := getAgentChat(t, h, repoBase(imported), created.ID)
	require.NotEmpty(t, detail.WorkspaceID, "fork must own a workspace")
	assert.Equal(t, parentID, detail.ParentID, "fork must be placed under the clicked row")
	ws := workspaceByID(t, h, imported, detail.WorkspaceID)
	require.NotNil(t, ws, "the new workspace must be listed by GET .../workspaces")
	if branch != "" {
		assert.Equal(t, branch, ws.Branch)
	}
	assert.Equal(t, created.ID, ws.OwningChatID, "the workspace list must name the fork's chat as owner")
	return created.ID, ws
}

func createChatWithProvider(
	t *testing.T,
	h *harness,
	base string,
	provider string,
	workspaceID string,
	parentID string,
) string {
	t.Helper()
	var created struct {
		ID string `json:"id"`
	}
	h.post(base+"/chats",
		map[string]string{"provider": provider, "workspaceId": workspaceID, "parentId": parentID},
		http.StatusCreated, &created)
	require.NotEmpty(t, created.ID, "create must respond with the new chat's id")
	h.QuiesceReactors()
	return created.ID
}

func readSpawnCwd(
	t *testing.T,
	h *harness,
	imported importedRepo,
	chatID string,
) string {
	t.Helper()
	detail := getAgentChat(t, h, repoBase(imported), chatID)
	require.NotEmpty(t, detail.LiveRunnerID, "a live chat must carry a live runner")
	require.NotEmpty(t, detail.TerminalSessionID, "a live chat must carry a terminal session")

	conn := h.dial(wsBase(imported) + "/terminals/" + detail.TerminalSessionID + "/ws")
	return readMarkedValue(t, conn, "CROWBAR_CWD:")
}

func readMarkedValue(
	t *testing.T,
	conn *websocket.Conn,
	marker string,
) string {
	t.Helper()
	require.NoError(t, conn.SetReadDeadline(time.Now().Add(terminalReadBound)))
	var buf strings.Builder
	for {
		mt, raw, err := conn.ReadMessage()
		require.NoError(t, err, "the marked value %q never arrived", marker)
		if mt != websocket.BinaryMessage {
			continue
		}
		data, _, ok := kit.ParseTerminalFrame(raw)
		if !ok {
			continue
		}
		buf.Write(data)
		if value, ok := valueAfterMarker(buf.String(), marker); ok {
			return value
		}
	}
}

func valueAfterMarker(
	text string,
	marker string,
) (string, bool) {
	idx := strings.Index(text, marker)
	if idx < 0 {
		return "", false
	}
	rest := text[idx+len(marker):]
	for i := 0; i < len(rest); i++ {
		if rest[i] < 0x20 || rest[i] == 0x7f {
			return strings.TrimSpace(rest[:i]), true
		}
	}
	return "", false
}

func toolCalls(t *testing.T, h *harness, chatID string) []ledger.ToolCall {
	t.Helper()
	seen := map[string]bool{}
	return rowsOf(t, chatRows(t, h, chatID), ledger.KindToolCall, func(b ledger.ToolCall) bool {
		first := !seen[b.ToolID]
		seen[b.ToolID] = true
		return first
	})
}
