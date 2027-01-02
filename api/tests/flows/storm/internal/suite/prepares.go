package suite

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/link"
	"github.com/char2cs/crowbar/api/tests/flows/storm/internal/scene"
)

const (
	openAddress = "0.0.0.0"
	uploadBody  = "hello world"
	iconName    = "icon.png"
	iconMode    = 0o600

	removedID = "stormgone"
)

func seedFolder(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	created, err := callOK(ctx, env, "home.folder.create", space(world, map[string]any{"name": "Seeded"}))
	if err != nil {
		return scene.World{}, err
	}
	world.FolderID, err = identifier(created, "id")
	return world, err
}

func seedTerminal(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	created, err := callOK(ctx, env, "home.terminal.create", space(world, nil))
	if err != nil {
		return scene.World{}, err
	}
	world.SessionID, err = identifier(created, "sessionId")
	return world, err
}

func seedDescriptor(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	_, err := callOK(ctx, env, "settings.chat.descriptor.add", descriptor(removedID))
	return world, err
}

func seedUpload(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	return world, beginUpload(ctx, env, world, uploadBody)
}

func beginUpload(
	ctx context.Context,
	env link.Env,
	world scene.World,
	body string,
) (
	err error,
) {
	begin := thread(world, map[string]any{"attachmentId": fresh("upload"), "fileName": "big.txt", "size": len(body)})
	if _, err = callOK(ctx, env, "home.thread.attachment.begin", begin); err != nil {
		return err
	}
	chunk := thread(world, map[string]any{"uploadId": fresh("upload"), "offset": 0, "data": body})
	_, err = callOK(ctx, env, "home.thread.attachment.append", chunk)
	return err
}

func openDevices(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	port, err := sandbox.FreePort(ctx)
	if err != nil {
		return scene.World{}, fmt.Errorf("open devices: %w", err)
	}
	address := net.JoinHostPort(openAddress, strconv.Itoa(port))
	_, err = callOK(ctx, env, "access.set", map[string]any{"enabled": true, "address": address})
	return world, err
}

func pairClient(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	world, err := openDevices(ctx, env, world)
	if err != nil {
		return scene.World{}, err
	}
	minted, err := callOK(ctx, env, "pair.code", map[string]any{})
	if err != nil {
		return scene.World{}, err
	}
	code, err := identifier(minted, "code")
	if err != nil {
		return scene.World{}, err
	}
	paired, err := callOK(ctx, env, "pair.redeem", map[string]any{"code": code, "name": "storm"})
	if err != nil {
		return scene.World{}, err
	}
	world.ClientID, err = identifier(paired, "clientId")
	return world, err
}

func identifier(
	response client.Response,
	field string,
) (
	id string,
	err error,
) {
	var data map[string]any
	if err = response.Data(&data); err != nil {
		return "", fmt.Errorf("seed: %w", err)
	}
	id, _ = data[field].(string)
	if id == "" {
		return "", fmt.Errorf("seed: answer %s has no %s: %w", response.Body, field, ErrSeed)
	}
	return id, nil
}

func seedRepo(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	repo, err := stage.BuildRepo(ctx, world.SpareDir, stage.RepoSpec{Commits: 1})
	if err != nil {
		return scene.World{}, fmt.Errorf("seed repo: %w", err)
	}
	created, err := callOK(ctx, env, "space.create", map[string]any{"name": uuid.NewString(), "path": repo.Path})
	if err != nil {
		return scene.World{}, err
	}
	world.RepoDir = repo.Path
	world.RepoSpace, err = identifier(created, "id")
	return world, err
}

func seedIcon(
	_ context.Context,
	_ link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		return scene.World{}, fmt.Errorf("seed icon: %w", err)
	}
	if err := os.WriteFile(filepath.Join(world.SpaceDir, iconName), encoded.Bytes(), iconMode); err != nil {
		return scene.World{}, fmt.Errorf("seed icon: %w", err)
	}
	return world, nil
}

const (
	readyDeadline = 30 * time.Second
	readyPoll     = 50 * time.Millisecond
	rowsBefore    = 50
	askKind       = "ask"
	guardedLevel  = "guarded"
	turnText      = "count to ten"
	trustKind     = "workspace_trust"
	shellKind     = "shell"
	shellStart    = "start"
	shellID       = "dev-server"
	shellText     = "start a background server"
)

var ErrNotReady = errors.New("storm: the thread never reached the state the route needs")

func endTurn(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	return world, until(ctx, env, "home.thread.get", thread(world, nil), func(body []byte) bool {
		state, ok := stateOf(body)
		return ok && !state.Working && state.LiveRunnerID == ""
	})
}

func promptRequest(
	world scene.World,
	id string,
) map[string]any {
	return thread(world, map[string]any{"text": turnText, "clientRequestId": id})
}

func finishTurn(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	if _, err := callOK(ctx, env, "home.thread.prompt", promptRequest(world, fresh("prepare"))); err != nil {
		return scene.World{}, err
	}
	return world, until(ctx, env, "home.thread.get", thread(world, nil), func(body []byte) bool {
		state, ok := stateOf(body)
		return ok && !state.Working && state.Title == turnText
	})
}

func startShell(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	request := thread(world, map[string]any{"text": shellText, "clientRequestId": fresh("prepare")})
	if _, err := callOK(ctx, env, "home.thread.prompt", request); err != nil {
		return scene.World{}, err
	}
	rows := map[string]any{"projectId": world.SpaceID, "chatId": world.ThreadID, "before": rowsBefore}
	return world, until(ctx, env, "thread.row.list", rows, runningShell)
}

func runningShell(
	body []byte,
) bool {
	for _, row := range decodeRows(body) {
		startedShell := row.Body.ShellID == shellID && row.Body.Phase == shellStart
		if row.Kind == shellKind && startedShell {
			return true
		}
	}
	return false
}

func startLongTurn(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	if _, err := callOK(ctx, env, "home.thread.prompt", promptRequest(world, fresh("retract"))); err != nil {
		return scene.World{}, err
	}
	return world, until(ctx, env, "home.thread.get", thread(world, nil), func(body []byte) bool {
		state, ok := stateOf(body)
		return ok && state.Working
	})
}

func queueBehindTurn(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	world, err := startLongTurn(ctx, env, world)
	if err != nil {
		return scene.World{}, err
	}
	_, err = callOK(ctx, env, "home.thread.prompt", promptRequest(world, fresh("unqueue")))
	return world, err
}

func waitOnTrust(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	if _, err := callOK(ctx, env, "home.thread.prompt", promptRequest(world, fresh("prepare"))); err != nil {
		return scene.World{}, err
	}
	err := until(ctx, env, "home.thread.get", thread(world, nil), func(body []byte) bool {
		answerID := trustAnswerOf(body)
		world.AnswerID = cmp.Or(answerID, world.AnswerID)
		return answerID != ""
	})
	return world, err
}

func trustAnswerOf(
	body []byte,
) string {
	state, ok := stateOf(body)
	if !ok || state.TerminalWait == nil {
		return ""
	}
	waiting := state.TerminalWait.Kind == trustKind && len(state.TerminalWait.Answers) > 0
	if !waiting {
		return ""
	}
	return state.TerminalWait.Answers[0].ID
}

func askPermission(
	ctx context.Context,
	env link.Env,
	world scene.World,
) (
	scene.World,
	error,
) {
	if _, err := callOK(ctx, env, "home.thread.permission-level", thread(world, map[string]any{"level": guardedLevel})); err != nil {
		return scene.World{}, err
	}
	if _, err := callOK(ctx, env, "home.thread.prompt", promptRequest(world, fresh("prepare"))); err != nil {
		return scene.World{}, err
	}
	rows := map[string]any{"projectId": world.SpaceID, "chatId": world.ThreadID, "before": rowsBefore}
	err := until(ctx, env, "thread.row.list", rows, func(body []byte) bool {
		world.ChoiceID = pendingAsk(body)
		return world.ChoiceID != ""
	})
	return world, err
}

func pendingAsk(
	body []byte,
) string {
	for _, row := range decodeRows(body) {
		if row.Kind == askKind && row.Body.Answerable {
			return row.Body.AskID
		}
	}
	return ""
}

func decodeRows(
	body []byte,
) []scene.ThreadRow {
	var listed struct {
		Data struct {
			Rows []scene.ThreadRow `json:"rows"`
		} `json:"data"`
	}
	if json.Unmarshal(body, &listed) != nil {
		return nil
	}
	return listed.Data.Rows
}

func stateOf(
	body []byte,
) (
	state scene.ThreadState,
	ok bool,
) {
	var wrapped struct {
		Data scene.ThreadState `json:"data"`
	}
	if json.Unmarshal(body, &wrapped) != nil {
		return state, false
	}
	return wrapped.Data, true
}

func until(
	ctx context.Context,
	env link.Env,
	action string,
	args map[string]any,
	ready func(body []byte) bool,
) error {
	request, err := env.Resolver.Resolve(daemon.V1, action, args)
	if err != nil {
		return fmt.Errorf("wait for %s: %w", action, err)
	}
	ctx, cancel := context.WithTimeout(ctx, readyDeadline)
	defer cancel()
	tick := time.NewTicker(readyPoll)
	defer tick.Stop()
	for {
		response, doErr := env.Caller.Do(ctx, request)
		accepted := doErr == nil && response.Status == http.StatusOK
		if accepted && ready(response.Body) {
			return nil
		}
		select {
		case <-tick.C:
		case <-ctx.Done():
			return fmt.Errorf("wait for %s: %w", action, errors.Join(ErrNotReady, ctx.Err()))
		}
	}
}
