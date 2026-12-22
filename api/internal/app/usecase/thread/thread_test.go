package thread_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/char2cs/crowbar/api/internal/app/usecase/thread"
	"github.com/char2cs/crowbar/api/internal/engine/agent"
)

func enginePorts(
	agents *agent.Agent,
) thread.Ports {
	reader, editor := agents.ThreadReader, agents.ThreadEditor
	runs := agents.Runs
	files := agents.Attachments
	feed := agents.Feed
	return thread.Ports{
		Registry:      reader,
		Settings:      editor,
		SurfaceSetter: editor,
		MoveCanceller: agents.ThreadRelocator,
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

	usecase := thread.New(enginePorts(&agent.Agent{}))

	assert.NotNil(t, usecase.Reads)
}

func TestNewWiresEveryRole(t *testing.T) {
	t.Parallel()

	usecase := thread.New(thread.Ports{})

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
