package signal

type Signal struct {
	Kind     string
	Space    string
	Target   string
	Revision int64
	Payload  []byte
}
