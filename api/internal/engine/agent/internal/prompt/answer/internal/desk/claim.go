package desk

type claim struct {
	slot *slot
	done chan struct{}
}
