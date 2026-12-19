package buffer

const (
	capacity     = 5000
	liveBuffer   = 256
	replayLast   = 500
	maxValue     = 2048
	maxAttrs     = 32
	redactedText = "[redacted]"
	sensitiveKey = `(?i)token|secret|passw(or)?d|authorization|api[-_]?key|private[-_]?key|bearer|cookie|credential|pairing`
)
