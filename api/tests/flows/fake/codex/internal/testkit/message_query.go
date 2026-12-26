package testkit

import "strings"

func Trace(
	messages []Message,
) (
	traced []string,
) {
	traced = make([]string, 0, len(messages))
	for _, received := range messages {
		entry := received.Method
		if item, isItem := received.Params["item"].(map[string]any); isItem {
			entry += ":" + Text(item["type"])
		}
		traced = append(traced, entry)
	}
	return traced
}

func Text(
	value any,
) string {
	asText, _ := value.(string)
	return asText
}

func Find(
	messages []Message,
	method string,
) Message {
	for _, received := range messages {
		if received.Method == method {
			return received
		}
	}
	return Message{}
}

func Items(
	messages []Message,
	method string,
	itemType string,
) (
	found []map[string]any,
) {
	for _, received := range messages {
		item, isItem := received.Params["item"].(map[string]any)
		matches := received.Method == method && isItem
		if matches && item["type"] == itemType {
			found = append(found, item)
		}
	}
	return found
}

func Completion(
	messages []Message,
) map[string]any {
	for index := len(messages) - 1; index >= 0; index-- {
		if messages[index].Method == methodTurn {
			completed, _ := messages[index].Params["turn"].(map[string]any)
			return completed
		}
	}
	return nil
}

func PlayedItems(
	Messages []Message,
) (
	played []string,
) {
	for _, entry := range Trace(Messages) {
		isItem := strings.HasPrefix(entry, "item/")
		isUser := strings.HasSuffix(entry, ":userMessage")
		if isItem && !isUser {
			played = append(played, entry)
		}
	}
	return played
}

func DeltasOf(
	Messages []Message,
) (
	deltas []string,
) {
	for _, received := range Messages {
		if received.Method == "item/agentMessage/delta" {
			deltas = append(deltas, Text(received.Params["delta"]))
		}
	}
	return deltas
}

func LastItem(
	Messages []Message,
) (
	last map[string]any,
) {
	for _, received := range Messages {
		item, isItem := received.Params["item"].(map[string]any)
		if isItem && item["type"] != "userMessage" {
			last = item
		}
	}
	return last
}
