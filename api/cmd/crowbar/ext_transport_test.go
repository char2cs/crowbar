package main

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEngineThatAcceptsButNeverAnswersExitsNineteen(t *testing.T) {
	release := make(chan struct{})
	socket := unixTestServer(t, func(
		_ http.ResponseWriter,
		_ *http.Request,
	) {
		<-release
	})
	t.Cleanup(func() { close(release) })
	r := newRig(t, socket, 50*time.Millisecond)

	err := runList(t.Context(), r.deps)

	require.Error(t, err)
	assert.Equal(t, 19, exitCodeOf(err))
	assert.Contains(t, err.Error(), "did not answer")
}

func TestEngineAnswersThatAreNotEnvelopesFail(t *testing.T) {
	r, _ := withEngine(t, reply(`<html>`))

	err := runList(t.Context(), r.deps)

	require.Error(t, err)
	assert.Equal(t, 1, exitCodeOf(err))
}
