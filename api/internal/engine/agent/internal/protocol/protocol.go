package protocol

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/protocol/internal/jsonrpcwire"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor"
)

const versionSeparator = "."

func CheckVersion(
	d *descriptor.Descriptor,
	actual string,
) error {
	declared := d.ProtocolVersion
	if declared == nil || actual == "" {
		return nil
	}
	belowMin := declared.Min != "" && versionLess(actual, declared.Min)
	aboveMax := declared.Max != "" && versionLess(declared.Max, actual)
	if belowMin || aboveMax {
		return fmt.Errorf(
			"protocol: %s: provider protocol %s is outside the supported range [%s, %s]",
			d.ID, actual, declared.Min, declared.Max,
		)
	}
	return nil
}

func APIFailureReason(err error) (
	reason string,
	ok bool,
) {
	var call *jsonrpcwire.JSONRPCCallError
	if !errors.As(err, &call) {
		return "", false
	}
	if call.Detail == "" {
		return call.Message, true
	}
	return call.Message + ": " + call.Detail, true
}

func versionLess(
	a string,
	b string,
) bool {
	left, right := strings.Split(a, versionSeparator), strings.Split(b, versionSeparator)
	for i := 0; i < len(left) || i < len(right); i++ {
		leftPart, rightPart := versionComponent(left, i), versionComponent(right, i)
		if leftPart != rightPart {
			return leftPart < rightPart
		}
	}
	return false
}

func versionComponent(
	parts []string,
	index int,
) int {
	if index >= len(parts) {
		return 0
	}
	number, err := strconv.Atoi(strings.TrimSpace(parts[index]))
	if err != nil {
		return 0
	}
	return number
}
