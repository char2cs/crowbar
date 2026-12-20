package rig

type recorder struct {
	Messages []string
}

func (r *recorder) Warn(message string) {
	r.Messages = append(r.Messages, message)
}
