//go:build integration

package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
)

func createRootChatIn(t *testing.T, h *harness, imported importedRepo, wsID string) string {
	t.Helper()
	var created struct {
		ID string `json:"id"`
	}
	h.post(repoBase(imported)+"/chats",
		map[string]any{"provider": "promotestub", "workspaceId": wsID, "parentId": ""},
		http.StatusCreated, &created)
	require.NotEmpty(t, created.ID)
	h.QuiesceReactors()
	h.Quiesce()
	return created.ID
}

func defaultWorkspaceOf(t *testing.T, h *harness, imported importedRepo) string {
	t.Helper()
	var workspaces []struct {
		ID        string `json:"id"`
		IsDefault bool   `json:"isDefault"`
	}
	h.get(repoBase(imported)+"/workspaces", &workspaces)
	for _, w := range workspaces {
		if w.IsDefault {
			return w.ID
		}
	}
	t.Fatal("no default workspace")
	return ""
}

func deleteAccepted(t *testing.T, h *harness, path string, discard bool) {
	t.Helper()
	require.NoError(t, deleteResponse(t, h, path, discard, http.StatusAccepted).Body.Close())
}

func deleteResponse(t *testing.T, h *harness, path string, discard bool, wantStatus int) *http.Response {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), http.MethodDelete, h.url+path, nil)
	require.NoError(t, err)
	if discard {
		req.Header.Set("Crowbar-Discard-Work", "true")
	}
	resp, err := h.server.Client().Do(req)
	require.NoError(t, err)
	require.Equal(t, wantStatus, resp.StatusCode, "DELETE %s", path)
	return resp
}

func failingPush(
	t *testing.T,
	h *harness,
) pushFixture {
	t.Helper()
	f := newImportFixture(t, h)
	f.pushBranchToOrigin(t, "feature/a", "main", "a\n")
	feed := recordSidebar(t, h)
	resp := h.raw(http.MethodPost, f.repoBase()+"/chats/import-batch",
		importBranches("feature/a"), http.StatusAccepted)
	require.NoError(t, resp.Body.Close())
	created := feed.awaitNewChat(hasWorkspace)
	wsID, _ := created["workspaceId"].(string)
	require.NotEmpty(t, wsID)

	h.Quiesce()
	ws, err := h.app.Repositories.Workspace.Get(t.Context(), wsID)
	require.NoError(t, err)
	require.NotEmpty(t, ws.WorktreePath)
	require.NoError(t, writeFile(ws.WorktreePath, "b.txt", "b\n"))
	runGit(t, ws.WorktreePath, "add", "b.txt")
	runGit(t, ws.WorktreePath, "commit", "-m", "b")
	require.NoError(t, os.Rename(f.origin, f.origin+".gone"))
	return pushFixture{chatID: owningChatID(t, h, wsID), wsID: wsID, origin: f.origin}
}

func importBranches(branches ...string) map[string]any {
	rows := make([]map[string]string, 0, len(branches))
	for _, b := range branches {
		rows = append(rows, map[string]string{"name": b, "chatId": uuid.NewString()})
	}
	return map[string]any{"branches": rows}
}

type importFixture struct {
	origin    string
	seed      string
	repoPath  string
	projectID string
	repoID    string
	mainWSID  string
}

func (f importFixture) post(t *testing.T, h *harness, key string, body any) (int, []byte) {
	t.Helper()
	return postKeyed(t, h, f.repoBase()+"/chats/import-batch", key, body)
}

func (f importFixture) pushBranchToOrigin(
	t *testing.T,
	branch string,
	base string,
	content string,
) string {
	t.Helper()
	return f.pushFileToOrigin(t, branch, base, "f.txt", content)
}

func (f importFixture) pushFileToOrigin(
	t *testing.T,
	branch string,
	base string,
	file string,
	content string,
) string {
	t.Helper()
	runGit(t, f.seed, "checkout", "-B", branch, base)
	require.NoError(t, writeFile(f.seed, file, content))
	runGit(t, f.seed, "add", file)
	runGit(t, f.seed, "commit", "-m", "on "+branch)
	runGit(t, f.seed, "push", "-u", "origin", branch)
	sha := strings.TrimSpace(runGitOut(t, f.seed, "rev-parse", "HEAD"))
	runGit(t, f.seed, "checkout", "main")
	return sha
}

func (f importFixture) repoBase() string {
	return "/v0/projects/" + f.projectID + "/repos/" + f.repoID
}

func newImportFixture(
	t *testing.T,
	h *harness,
) importFixture {
	t.Helper()
	root := t.TempDir()

	origin := filepath.Join(root, "origin.git")
	runGit(t, root, "init", "--bare", "-b", "main", origin)

	seed := filepath.Join(root, "seed")
	runGit(t, root, "clone", origin, seed)
	runGit(t, seed, "config", "user.email", "t@t.dev")
	runGit(t, seed, "config", "user.name", "t")
	runGit(t, seed, "checkout", "-b", "main")
	require.NoError(t, writeFile(seed, "README.md", "c1\n"))
	runGit(t, seed, "add", "README.md")
	runGit(t, seed, "commit", "-m", "c1")
	runGit(t, seed, "push", "-u", "origin", "main")

	repoPath := filepath.Join(root, "repo")
	runGit(t, root, "clone", origin, repoPath)
	runGit(t, repoPath, "config", "user.email", "t@t.dev")
	runGit(t, repoPath, "config", "user.name", "t")
	runGit(t, repoPath, "checkout", "--detach")

	projectID, repoID := createProjectAndRepo(t, h, repoPath)

	h.Quiesce()
	var mainWSID string
	for _, c := range listChats(t, h, projectID, repoID) {
		if c.Worktree != nil && c.Worktree.Branch == "main" && c.Worktree.HeldByPath == "" {
			mainWSID = c.WorkspaceID
			break
		}
	}
	require.NotEmpty(t, mainWSID, "import must provision main as a locked managed worktree")

	return importFixture{
		origin:    origin,
		seed:      seed,
		repoPath:  repoPath,
		projectID: projectID,
		repoID:    repoID,
		mainWSID:  mainWSID,
	}
}

func postKeyed(
	t *testing.T,
	h *harness,
	path string,
	key string,
	body any,
) (int, []byte) {
	t.Helper()
	encoded, err := json.Marshal(body)
	require.NoError(t, err)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, h.url+path, bytes.NewReader(encoded))
	require.NoError(t, err)
	req.Header.Set("Idempotency-Key", key)
	req.Header.Set("Content-Type", "application/json")
	resp, err := h.server.Client().Do(req)
	require.NoError(t, err)
	defer func() { require.NoError(t, resp.Body.Close()) }()
	raw, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, raw
}

type pushFixture struct {
	chatID string
	wsID   string
	origin string
}

func repoBase(
	imported importedRepo,
) string {
	return "/v0/projects/" + imported.projectID + "/repos/" + imported.repoID
}

func workspacesOnBranch(t *testing.T, h *harness, repoID, branch string) []domain.Workspace {
	t.Helper()
	h.Quiesce()
	all, err := h.app.Repositories.Workspace.List(t.Context())
	require.NoError(t, err)
	var out []domain.Workspace
	for _, ws := range all {
		if ws.RepoID == repoID && ws.Branch == branch && ws.Status != domain.WorkspaceStatusDeleted {
			out = append(out, ws)
		}
	}
	return out
}
