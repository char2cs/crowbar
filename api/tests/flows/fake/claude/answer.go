package main

import "encoding/json"

const (
	decisionBlock = "block"
	decisionDeny  = "deny"
)

type Answer struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
	Output   struct {
		PermissionDecision string `json:"permissionDecision"`
		Decision           struct {
			Behavior string `json:"behavior"`
		} `json:"decision"`
	} `json:"hookSpecificOutput"`
}

func ParseAnswer(
	raw string,
) (
	answer Answer,
) {
	if err := json.Unmarshal([]byte(raw), &answer); err != nil {
		return Answer{}
	}
	return answer
}

func (a Answer) BlocksStop() bool {
	return a.Decision == decisionBlock
}

func (a Answer) DeniesTool() bool {
	return a.Output.PermissionDecision == decisionDeny
}

func (a Answer) DeniesPermission() bool {
	return a.Output.Decision.Behavior == decisionDeny
}
