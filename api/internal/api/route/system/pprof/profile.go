package pprof

import (
	"net/http"
	stdpprof "net/http/pprof"
)

const (
	pathCmdline = "/cmdline"
	pathProfile = "/profile"
	pathSymbol  = "/symbol"
	pathTrace   = "/trace"
)

func profileHandler(
	rest string,
) http.HandlerFunc {
	switch rest {
	case pathCmdline:
		return stdpprof.Cmdline
	case pathProfile:
		return stdpprof.Profile
	case pathSymbol:
		return stdpprof.Symbol
	case pathTrace:
		return stdpprof.Trace
	default:
		return stdpprof.Index
	}
}
