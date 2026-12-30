package option

import "github.com/char2cs/crowbar/api/internal/domain/extension/threadflow"

type Options struct {
	NewestFirst bool
	Folded      bool
	Fixed       bool
	Attention   Attention
	Flow        threadflow.Ref
}
