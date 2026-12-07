package transcript

type keys struct {
	turns      []keptTurn
	provider   map[string]string
	messages   map[string]messageKeys
	lastMain   map[string]string
	tools      map[string]toolKeys
	asks       map[string]PendingAsk
	compaction compaction
}
