package option

type Attention string

const (
	AttentionNone    Attention = ""
	AttentionWaiting Attention = "waiting"
	AttentionFailed  Attention = "failed"
)

func (a Attention) Known() bool {
	return a == AttentionNone || a == AttentionWaiting || a == AttentionFailed
}
