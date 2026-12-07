package transcript

type turnState struct {
	Turn
	provider, sessionID, persists string
	startSeq, closeSeq            int64
}
