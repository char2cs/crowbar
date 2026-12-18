package process_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/expect"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
)

func drain(child *process.Child) (chunks []process.Chunk) {
	for {
		chunk, found, err := child.Read()
		if err != nil || !found {
			return chunks
		}
		chunks = append(chunks, chunk)
	}
}

func TestChildReadYieldsChunksInOrder(t *testing.T) {
	chunks := []process.Chunk{{Data: []byte("out")}, {Stderr: true, Data: []byte("err")}}
	child := process.NewChild(chunks, 3)
	expect.Equal(t, drain(child), chunks)
	exit, err := child.Wait()
	expect.NoError(t, err)
	expect.Equal(t, exit, int32(3))
}

func TestChildKill(t *testing.T) {
	child := process.NewChild([]process.Chunk{{Data: []byte("out")}}, 0)
	child.Kill()
	expect.Equal(t, len(drain(child)), 0)
	expect.Equal(t, child.Killed(), true)
}

func TestChildOutputSplitsStreams(t *testing.T) {
	child := process.NewChild([]process.Chunk{
		{Data: []byte("a")},
		{Stderr: true, Data: []byte("x")},
		{Data: []byte("b")},
	}, 0)
	stdout, stderr := child.Output()
	expect.Equal(t, string(stdout), "ab")
	expect.Equal(t, string(stderr), "x")
}
