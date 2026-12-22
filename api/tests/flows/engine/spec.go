package engine

import (
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/sandbox"
)

type Spec struct {
	Binary   daemon.Binary
	Home     sandbox.Home
	Dir      string
	Env      map[string]string
	Version  daemon.APIVersion
	Timeouts Timeouts
	Host     string
	Fakes    string
}

func (s Spec) HostFlag() string {
	if s.Host == "" {
		return hostUnix
	}
	return s.Host
}

func (s Spec) workingDir() string {
	if s.Dir == "" {
		return s.Home.Root
	}
	return s.Dir
}
