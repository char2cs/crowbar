package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/app/usecase/thread/internal/spy"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func enginePorts(
	threads *agent.Threads,
	runs *agent.Runs,
	files *agent.Attachments,
	feed *agent.Feed,
) thread.Ports {
	return thread.Ports{
		Registry:      threads,
		Settings:      threads,
		SurfaceSetter: threads,
		MoveCanceller: threads,
		Prompter:      runs,
		Answerer:      runs,
		Stopper:       runs,
		Resumer:       runs,
		Storage:       files,
		Chunker:       files,
		Snapshots:     feed,
		Pages:         feed,
		Evidence:      feed,
		Surface:       feed,
	}
}

func TestEngineRolesFillThePorts(t *testing.T) {
	t.Parallel()

	usecase := thread.New(enginePorts(nil, nil, nil, nil))

	assert.NotNil(t, usecase.Reads)
}

func TestNewWiresEveryRole(t *testing.T) {
	t.Parallel()

	usecase := spy.NewUsecase(&spy.Agent{}, &spy.Files{})

	assert.NotNil(t, usecase.Creation)
	assert.NotNil(t, usecase.Retries)
	assert.NotNil(t, usecase.Reads)
	assert.NotNil(t, usecase.Edits)
	assert.NotNil(t, usecase.Surface)
	assert.NotNil(t, usecase.Structure)
	assert.NotNil(t, usecase.Prompts)
	assert.NotNil(t, usecase.Answers)
	assert.NotNil(t, usecase.Halts)
	assert.NotNil(t, usecase.Sessions)
	assert.NotNil(t, usecase.Attachments)
	assert.NotNil(t, usecase.Uploads)
	assert.NotNil(t, usecase.Feeds)
	assert.NotNil(t, usecase.Artifacts)
}
