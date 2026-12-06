package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"strings"
)

const (
	hookTypeHTTP      = "http"
	shellBinary       = "sh"
	shellCommandFlag  = "-c"
	headerContentType = "Content-Type"
	contentTypeJSON   = "application/json"
	statusRefusedFrom = 400
	envHookCommand    = "FAKE_CLAUDE_HOOK_COMMAND"
	shellScript       = "eval \"$" + envHookCommand + "\""
)

type Hook struct {
	Type    string            `json:"type"`
	Command string            `json:"command"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

func (h Hook) Run(
	ctx context.Context,
	body []byte,
) (
	answer string,
	err error,
) {
	if h.Type == hookTypeHTTP {
		return h.post(ctx, body)
	}
	return h.execute(ctx, body)
}

func (h Hook) Route() string {
	if h.Type == hookTypeHTTP {
		return path.Base(h.URL)
	}
	fields := strings.Fields(h.Command)
	if len(fields) == 0 {
		return ""
	}
	return path.Base(fields[len(fields)-1])
}

func (h Hook) post(
	ctx context.Context,
	body []byte,
) (
	answer string,
	err error,
) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, h.URL, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("post hook: %w", err)
	}
	request.Header.Set(headerContentType, contentTypeJSON)
	for name, value := range h.Headers {
		request.Header.Set(name, value)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return "", fmt.Errorf("post hook: %w", err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	reply, err := io.ReadAll(response.Body)
	if err != nil {
		return "", fmt.Errorf("post hook: read answer: %w", err)
	}
	if response.StatusCode >= statusRefusedFrom {
		return "", HookRefusedError{Route: h.Route(), Status: response.StatusCode, Body: strings.TrimSpace(string(reply))}
	}
	return strings.TrimSpace(string(reply)), nil
}

func (h Hook) execute(
	ctx context.Context,
	body []byte,
) (
	answer string,
	err error,
) {
	command := exec.CommandContext(ctx, shellBinary, shellCommandFlag, shellScript)
	command.Env = append(os.Environ(), envHookCommand+"="+h.Command)
	command.Stdin = bytes.NewReader(body)
	output, err := command.Output()
	if err != nil {
		return "", fmt.Errorf("run hook command: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}
