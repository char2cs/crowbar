package conform_test

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/char2cs/crowbar/api/internal/testutil/peer"
)

type transcript struct {
	Version string `yaml:"version"`
	Help    string `yaml:"help"`
	Boot    struct {
		Screen   string   `yaml:"screen"`
		ExitCode *int     `yaml:"exit_code"`
		Hooks    []string `yaml:"hooks"`
		Modal    bool     `yaml:"modal"`
	} `yaml:"boot"`
	Turn struct {
		Hooks        []string `yaml:"hooks"`
		WriteSession bool     `yaml:"write_session"`
	} `yaml:"turn"`
	UnknownResume string            `yaml:"unknown_resume"`
	Serve         string            `yaml:"serve"`
	Payloads      map[string]string `yaml:"payloads"`
}

func defaultPayload(event string) string {
	switch event {
	case "session_start":
		return `{"session_id":"{session}"}`
	case "user_prompt":
		return `{"session_id":"{session}","prompt":"{prompt}"}`
	case "turn_stop":
		return `{"session_id":"{session}","last_assistant_message":"ok"}`
	}
	return ""
}

func fakeTUI(
	played transcript,
	args []string,
) int {
	hooks := hookCommands(args)
	session := fakeUserID
	say(played.Boot.Screen)
	if played.Boot.Modal {
		waitForKill()
	}
	if id := argAfter(args, "--resume"); id != "" {
		if !resumable(played, id) {
			return 1
		}
		session = id
	}
	if played.Boot.ExitCode != nil {
		return *played.Boot.ExitCode
	}
	for _, event := range played.Boot.Hooks {
		fireHook(played, hooks, event, session, "")
	}
	lines := bufio.NewScanner(os.Stdin)
	for lines.Scan() {
		prompt := strings.TrimSpace(lines.Text())
		if prompt != "" {
			runTurn(played, hooks, session, prompt)
		}
	}
	waitForKill()
	return 0
}

func runTurn(
	played transcript,
	hooks map[string]string,
	session string,
	prompt string,
) {
	if played.Turn.WriteSession {
		_ = os.MkdirAll(filepath.Dir(sessionFile(session)), 0o750)
		_ = os.WriteFile(sessionFile(session), []byte("{}\n"), 0o600)
	}
	for _, event := range played.Turn.Hooks {
		fireHook(played, hooks, event, session, prompt)
	}
}

func resumable(
	played transcript,
	id string,
) bool {
	if _, err := os.Stat(sessionFile(id)); err == nil {
		return true
	}
	if played.UnknownResume == "hang" {
		waitForKill()
	}
	if played.UnknownResume == "silent" {
		return false
	}
	say("No conversation found with session ID: " + id + "\n")
	return false
}

func fireHook(
	played transcript,
	hooks map[string]string,
	event string,
	session string,
	prompt string,
) {
	command, ok := hooks[event]
	if !ok {
		return
	}
	payload := played.Payloads[event]
	if payload == "" {
		payload = defaultPayload(event)
	}
	payload = strings.NewReplacer("{session}", session, "{prompt}", prompt).Replace(payload)
	run := exec.CommandContext(context.Background(), "sh", "-c", command)
	run.Stdin = strings.NewReader(payload)
	_ = run.Run()
}

func fakeServe(played transcript) int {
	if played.Serve == "exit" {
		return 1
	}
	serve := peer.NewLinePeer(os.Stdin, os.Stdout)
	for {
		raw, err := serve.Read()
		if err != nil {
			return 0
		}
		var request struct {
			ID json.RawMessage `json:"id"`
		}
		unanswerable := json.Unmarshal(raw, &request) != nil || request.ID == nil
		if unanswerable || played.Serve == "hang" {
			continue
		}
		reply := map[string]any{"jsonrpc": "2.0", "id": request.ID, "result": map[string]any{}}
		if serve.WriteJSON(reply) != nil {
			return 0
		}
	}
}

func sessionFile(id string) string {
	return filepath.Join(os.Getenv(homeEnv), "sessions", id+".jsonl")
}
