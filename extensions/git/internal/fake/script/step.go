package script

import (
	"slices"

	"github.com/char2cs/crowbar/extensions/git/internal/fake/fault"
	"github.com/char2cs/crowbar/extensions/git/internal/fake/process"
)

type Step struct {
	Template string
	Args     []string
	Stdout   string
	Stderr   string
	Exit     int32
	Failure  *fault.Error
}

func (s Step) answers(cmd process.Command) bool {
	return s.Template == cmd.Template && slices.Equal(s.Args, cmd.Args)
}

func (s Step) chunks() (chunks []process.Chunk) {
	if s.Stdout != "" {
		chunks = append(chunks, process.Chunk{Data: []byte(s.Stdout)})
	}
	if s.Stderr != "" {
		chunks = append(chunks, process.Chunk{Stderr: true, Data: []byte(s.Stderr)})
	}
	return chunks
}
