package ledger

type turnState struct {
	Turn
	provider, sessionID, persists string
	startSeq, closeSeq            int64
}
