package fake_test

import (
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/fake"
)

func drain(child *fake.Child) (chunks []fake.Chunk) {
	for {
		chunk, found, err := child.Read()
		if err != nil || !found {
			return chunks
		}
		chunks = append(chunks, chunk)
	}
}

func TestChildReadYieldsChunksInOrder(t *testing.T) {
	chunks := []fake.Chunk{{Data: []byte("out")}, {Stderr: true, Data: []byte("err")}}
	child := fake.NewChild(chunks, 3)
	requireEqual(t, drain(child), chunks)
	exit, err := child.Wait()
	requireNoError(t, err)
	requireEqual(t, exit, int32(3))
}

func TestChildKill(t *testing.T) {
	child := fake.NewChild([]fake.Chunk{{Data: []byte("out")}}, 0)
	child.Kill()
	requireEqual(t, len(drain(child)), 0)
	requireEqual(t, child.Killed(), true)
}

func TestChildOutputSplitsStreams(t *testing.T) {
	child := fake.NewChild([]fake.Chunk{
		{Data: []byte("a")},
		{Stderr: true, Data: []byte("x")},
		{Data: []byte("b")},
	}, 0)
	stdout, stderr := child.Output()
	requireEqual(t, string(stdout), "ab")
	requireEqual(t, string(stderr), "x")
}
