package provisionhost

type Recorder struct {
	Messages []string
}

func (r *Recorder) Warn(message string) {
	r.Messages = append(r.Messages, message)
}
