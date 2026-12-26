package double

import (
	"context"
	"errors"
	"net/http"
	"sync"

	"github.com/char2cs/crowbar/api/tests/flows/client"
)

var ErrScripted = errors.New("scripted failure")

type ScriptedCaller struct {
	guard   sync.Mutex
	Answers map[string]string
	Failing string
	calls   []string
}

func (c *ScriptedCaller) Call(
	_ context.Context,
	action string,
	_ map[string]any,
) (
	client.Response,
	error,
) {
	c.guard.Lock()
	defer c.guard.Unlock()
	c.calls = append(c.calls, action)
	if action == c.Failing {
		return client.Response{}, ErrScripted
	}
	body, known := c.Answers[action]
	if !known {
		body = `{}`
	}
	return client.Response{Status: http.StatusOK, Body: []byte(`{"data":` + body + `}`)}, nil
}

func (c *ScriptedCaller) Seen() []string {
	c.guard.Lock()
	defer c.guard.Unlock()
	return append([]string(nil), c.calls...)
}
