package output_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/extensions/git/internal/cli/output"
	"github.com/char2cs/crowbar/extensions/git/internal/cli/spawn"
)

type scriptedChild struct {
	chunks []spawn.Chunk
	broken error
}

func (c *scriptedChild) Read() (
	chunk spawn.Chunk,
	found bool,
	err error,
) {
	if len(c.chunks) == 0 {
		return spawn.Chunk{}, false, c.broken
	}
	chunk, c.chunks = c.chunks[0], c.chunks[1:]
	return chunk, true, nil
}

func (c *scriptedChild) Wait() (
	exit int32,
	err error,
) {
	return 0, nil
}

func (c *scriptedChild) Kill() {}

func TestStreamsKeepBothOutputsApart(t *testing.T) {
	stdout, stderr := output.NewText(9), output.NewText(9)
	child := &scriptedChild{chunks: []spawn.Chunk{{Data: []byte("a")}, {Stderr: true, Data: []byte("w")}, {Data: []byte("b")}}}

	err := output.Streams{Stdout: stdout, Stderr: stderr}.Drain(child)

	if err != nil {
		t.Fatal(err)
	}
	if stdout.String() != "ab" || stderr.String() != "w" {
		t.Fatalf("stdout %q, stderr %q", stdout.String(), stderr.String())
	}
}

type failureCase struct {
	name  string
	child *scriptedChild
	want  error
}

func (tc failureCase) run(t *testing.T) {
	err := output.Streams{Stdout: output.NewText(1), Stderr: output.NewText(1)}.Drain(tc.child)
	if !errors.Is(err, tc.want) {
		t.Fatalf("err = %v, want %v", err, tc.want)
	}
}

func TestStreamsStopAtTheFirstFailure(t *testing.T) {
	broken := errors.New("broken")
	cases := []failureCase{
		{name: "reading", child: &scriptedChild{broken: broken}, want: broken},
		{name: "writing", child: &scriptedChild{chunks: []spawn.Chunk{{Data: []byte("ab")}}}, want: output.ErrTooLarge},
	}
	for _, tc := range cases {
		t.Run(tc.name, tc.run)
	}
}
