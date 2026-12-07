package convert

import (
	"encoding/json"
	"fmt"
	"log/slog"
)

func ClientLenses(
	raw json.RawMessage,
	canRun func(string) bool,
) json.RawMessage {
	var lenses []map[string]json.RawMessage
	if err := json.Unmarshal(raw, &lenses); err == nil {
		return clientLensList(lenses, raw, canRun)
	}
	var lens map[string]json.RawMessage
	if !decodes(raw, &lens) || lens == nil {
		return raw
	}
	if err := clientLens(lens, canRun); err != nil {
		slog.Warn("lsp: code lens dropped", "entry", entryName(lens), "err", err)
		return json.RawMessage("null")
	}
	return marshalOr(lens, raw)
}

func clientLensList(
	lenses []map[string]json.RawMessage,
	fallback json.RawMessage,
	canRun func(string) bool,
) json.RawMessage {
	kept := lenses[:0]
	for _, lens := range lenses {
		if err := clientLens(lens, canRun); err != nil {
			slog.Warn("lsp: code lens dropped", "entry", entryName(lens), "err", err)
			continue
		}
		kept = append(kept, lens)
	}
	return marshalOr(kept, fallback)
}

func clientLens(
	lens map[string]json.RawMessage,
	canRun func(string) bool,
) error {
	cmd, ok := lens["command"]
	if !ok {
		return nil
	}
	name, err := commandName(cmd)
	if err != nil || canRun(name) {
		return err
	}
	var title struct {
		Title string `json:"title"`
	}
	if err := json.Unmarshal(cmd, &title); err != nil {
		return fmt.Errorf("convert: lens command title: %w", err)
	}
	lens["command"] = marshalOr(map[string]string{"title": title.Title, "command": ""}, cmd)
	return nil
}
