package conversation

type Key string

func TurnKey(
	id string,
) Key {
	return Key("turn:" + id)
}

func PromptKey(
	requestID string,
) Key {
	return Key("prompt:" + requestID)
}

func MessageKey(
	turnID string,
	messageID string,
) Key {
	return Key("message:" + turnID + ":" + messageID)
}

func CallKey(
	toolID string,
) Key {
	return Key("call:" + toolID)
}

func AskKey(
	id string,
) Key {
	return Key("ask:" + id)
}

func ShellKey(
	id string,
) Key {
	return Key("shell:" + id)
}

func SubagentKey(
	scope string,
) Key {
	return Key("subagent:" + scope)
}

func PlanKey(
	scope string,
) Key {
	return Key("plan:" + scope)
}

func MoveKey(
	requestID string,
) Key {
	return Key("move:" + requestID)
}

func QueueKey() Key { return Key("queue") }
