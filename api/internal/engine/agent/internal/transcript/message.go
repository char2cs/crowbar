package transcript

type message struct {
	MessageText
	reply     string
	chunks    map[int]chunk
	completes []string
	forced    bool
	late      bool
}
