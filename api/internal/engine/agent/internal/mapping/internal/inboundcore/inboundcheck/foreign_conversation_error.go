package inboundcheck

import (
	"errors"
	"fmt"
)

var ErrForeignConversation = errors.New("agents: hook does not describe this CLI's own conversation")

type ForeignConversationError struct {
	Field string
}

func (e *ForeignConversationError) Error() string {
	return fmt.Sprintf(
		"%s (missing %q)",
		ErrForeignConversation,
		e.Field,
	)
}

func (e *ForeignConversationError) Unwrap() error {
	return ErrForeignConversation
}
