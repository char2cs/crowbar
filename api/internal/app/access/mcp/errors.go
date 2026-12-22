package mcp

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

var (
	ErrUnauthorized  = problem.ErrUnauthorized
	ErrToolsDisabled = errors.New("agenttools: Crowbar's tools are switched off for this provider " +
		"(Settings → Providers → Tools); no tool call will be served")
)
