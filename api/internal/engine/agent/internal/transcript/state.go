package transcript

import (
	"time"
)

type State struct {
	ChatID   string
	head     int64
	receipts map[string]Prompt
	pending  []string

	conversations []Conversation
	current       map[string]int
	clearedAt     time.Time

	live     RunnerStarted
	hasLive  bool
	launches map[string]RunnerStarted
	lastExit RunnerExit
	hasExit  bool

	turn    turnState
	hasTurn bool
	agents  SubagentBook
	plan    []PlanItem
	effort  string
	moves   moves
	shells  map[string]Shell

	keys keys
}
