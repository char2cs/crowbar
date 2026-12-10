package registry

import "github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/grant"

const (
	AgentsStartCapability = grant.AgentsStart
	SecretCapability      = grant.Secret
	FSReadCapability      = grant.FSRead
	FSReadWriteCapability = grant.FSReadWrite
)
