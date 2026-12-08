package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	headerAccept         = "application/json, text/event-stream"
	headerSessionID      = "Mcp-Session-Id"
	contentTypeEvents    = "text/event-stream"
	eventDataPrefix      = "data:"
	statusMCPRefusedFrom = 400
	maxEventBytes        = 1 << 24
)

var ErrNoReply = errors.New("mcp server sent no reply to the request")

type httpTransport struct {
	name    string
	target  MCPServer
	session string
}

func (h *httpTransport) exchange(
	ctx context.Context,
	id int,
	message rpcMessage,
) (
	reply rpcReply,
	err error,
) {
	response, err := h.send(ctx, message)
	if err != nil {
		return rpcReply{}, err
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if session := response.Header.Get(headerSessionID); session != "" {
		h.session = session
	}
	return readReply(response, id)
}

func (h *httpTransport) notify(
	ctx context.Context,
	message rpcMessage,
) error {
	response, err := h.send(ctx, message)
	if err != nil {
		return err
	}
	return response.Body.Close()
}

func (h *httpTransport) close() error {
	return nil
}

func (h *httpTransport) send(
	ctx context.Context,
	message rpcMessage,
) (
	response *http.Response,
	err error,
) {
	body, err := json.Marshal(message)
	if err != nil {
		return nil, fmt.Errorf("send to %s: %w", h.name, err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, h.target.URL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("send to %s: %w", h.name, err)
	}
	request.Header.Set(headerContentType, contentTypeJSON)
	request.Header.Set("Accept", headerAccept)
	for name, value := range h.target.Headers {
		request.Header.Set(name, value)
	}
	if h.session != "" {
		request.Header.Set(headerSessionID, h.session)
	}
	response, err = http.DefaultClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("send to %s: %w", h.name, err)
	}
	if response.StatusCode >= statusMCPRefusedFrom {
		refusal, readErr := io.ReadAll(response.Body)
		refused := HookRefusedError{Route: h.name, Status: response.StatusCode, Body: strings.TrimSpace(string(refusal))}
		return nil, errors.Join(refused, readErr, response.Body.Close())
	}
	return response, nil
}

func readReply(
	response *http.Response,
	id int,
) (
	reply rpcReply,
	err error,
) {
	if !strings.HasPrefix(response.Header.Get(headerContentType), contentTypeEvents) {
		err = json.NewDecoder(response.Body).Decode(&reply)
		return reply, err
	}
	scanner := bufio.NewScanner(response.Body)
	scanner.Buffer(nil, maxEventBytes)
	for scanner.Scan() {
		data, isData := strings.CutPrefix(scanner.Text(), eventDataPrefix)
		if !isData || json.Unmarshal([]byte(strings.TrimSpace(data)), &reply) != nil {
			continue
		}
		if reply.ID != nil && *reply.ID == id {
			return reply, nil
		}
	}
	return rpcReply{}, errors.Join(ErrNoReply, scanner.Err())
}
