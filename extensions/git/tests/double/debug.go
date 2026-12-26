package double

type Debug struct {
	Messages []string
}

func (d *Debug) Debug(message string) {
	d.Messages = append(d.Messages, message)
}
