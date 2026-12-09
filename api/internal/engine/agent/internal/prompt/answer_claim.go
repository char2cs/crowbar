package prompt

type answerClaim struct {
	slot *answerSlot
	done chan struct{}
}
