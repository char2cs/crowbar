package convert

import (
	"encoding/json"
	"log/slog"
)

func ClientCodeActions(
	worktreePath string,
	raw json.RawMessage,
	canRun func(string) bool,
) json.RawMessage {
	var actions []map[string]json.RawMessage
	if !decodes(raw, &actions) {
		return raw
	}
	kept := make([]map[string]json.RawMessage, 0, len(actions))
	for _, action := range actions {
		keep, err := clientCodeAction(worktreePath, action, canRun)
		if err != nil {
			slog.Warn("lsp: code action dropped", "entry", entryName(action), "err", err)
			continue
		}
		if keep {
			kept = append(kept, action)
		}
	}
	return marshalOr(kept, raw)
}

func clientCodeAction(
	worktreePath string,
	action map[string]json.RawMessage,
	canRun func(string) bool,
) (
	keep bool,
	err error,
) {
	var bare string
	if json.Unmarshal(action["command"], &bare) == nil && bare != "" {
		return canRun(bare), nil
	}
	if err := dropUnrunnable(action, canRun); err != nil {
		return false, err
	}
	if edit, ok := action["edit"]; ok {
		action["edit"] = RelWorkspaceEdit(worktreePath, edit)
	}
	_, hasEdit := action["edit"]
	_, hasCommand := action["command"]
	return hasEdit || hasCommand, nil
}

func dropUnrunnable(
	action map[string]json.RawMessage,
	canRun func(string) bool,
) error {
	cmd, ok := action["command"]
	if !ok {
		return nil
	}
	name, err := commandName(cmd)
	if err != nil || canRun(name) {
		return err
	}
	delete(action, "command")
	return nil
}
