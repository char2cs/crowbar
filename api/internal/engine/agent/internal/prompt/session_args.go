package prompt

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/mapping"
)

type SessionArgs interface {
	ResumeArg(
		d *mapping.AliasDescriptor,
	) (
		string,
		bool,
	)
	SessionAssignArg(
		d *mapping.AliasDescriptor,
	) (
		string,
		bool,
	)
}
