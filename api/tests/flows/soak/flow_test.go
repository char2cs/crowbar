package soak_test

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/char2cs/crowbar/api/tests/flows/client"
	"github.com/char2cs/crowbar/api/tests/flows/soak"
)

var errScripted = errors.New("scripted failure")

type scriptedCaller struct {
	guard   sync.Mutex
	answers map[string]string
	failing string
	calls   []string
}

func (c *scriptedCaller) Call(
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
	if action == c.failing {
		return client.Response{}, errScripted
	}
	body, known := c.answers[action]
	if !known {
		body = `{}`
	}
	return client.Response{Status: 200, Body: []byte(`{"data":` + body + `}`)}, nil
}

func (c *scriptedCaller) seen() []string {
	c.guard.Lock()
	defer c.guard.Unlock()
	return append([]string(nil), c.calls...)
}

type tickingClock struct{}

func (tickingClock) Now() time.Time {
	return time.Unix(0, 0)
}

func (tickingClock) Ticker(
	time.Duration,
) (
	<-chan time.Time,
	func(),
) {
	ticks := make(chan time.Time)
	done := make(chan struct{})
	go func() {
		for {
			select {
			case ticks <- time.Unix(0, 0):
			case <-done:
				return
			}
		}
	}()
	return ticks, func() { close(done) }
}

func flowOver(
	caller soak.Caller,
) soak.Flow {
	targets := soak.Targets{Space: "space-1", RepoSpace: "repo-1", GitFolder: "folder-1"}
	return soak.Flow{Caller: caller, Clock: tickingClock{}, Targets: targets, Reconnect: func(context.Context) error { return nil }}
}

func runCycle(
	name string,
) func(context.Context, soak.Flow) error {
	for _, cycle := range soak.Cycles() {
		if cycle.Name == name {
			return cycle.Run
		}
	}
	return nil
}
