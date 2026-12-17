package soak_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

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
	ticks <-chan time.Time,
	stop func(),
) {
	channel := make(chan time.Time)
	done := make(chan struct{})
	go tickUntil(channel, done)
	return channel, func() { close(done) }
}

func tickUntil(
	ticks chan<- time.Time,
	done <-chan struct{},
) {
	for {
		select {
		case ticks <- time.Unix(0, 0):
		case <-done:
			return
		}
	}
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

func TestCyclesListEveryFlowOfTheMix(t *testing.T) {
	names := make([]string, 0, len(soak.Cycles()))
	for _, cycle := range soak.Cycles() {
		names = append(names, cycle.Name)
	}

	assert.Equal(t, []string{"thread", "terminal", "tree", "git", "reconnect"}, names)
}
