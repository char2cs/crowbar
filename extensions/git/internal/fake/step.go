package fake

import "slices"

type Step struct {
	Template string
	Args     []string
	Stdout   string
	Stderr   string
	Exit     int32
	Failure  *Error
}

func (s Step) answers(cmd Command) bool {
	return s.Template == cmd.Template && slices.Equal(s.Args, cmd.Args)
}

func (s Step) chunks() (chunks []Chunk) {
	if s.Stdout != "" {
		chunks = append(chunks, Chunk{Data: []byte(s.Stdout)})
	}
	if s.Stderr != "" {
		chunks = append(chunks, Chunk{Stderr: true, Data: []byte(s.Stderr)})
	}
	return chunks
}
