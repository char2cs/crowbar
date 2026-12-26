package live

type HookRecord struct {
	Event   string
	Payload []byte
	at      int64
}
