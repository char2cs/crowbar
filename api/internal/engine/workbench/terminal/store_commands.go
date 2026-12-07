package terminal

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
)

var errCommandsSource = errors.New("terminal: startup commands: unsupported column type")

type StoreCommands []string

func (StoreCommands) GormDataType() string {
	return "text"
}

func (c StoreCommands) Value() (
	driver.Value,
	error,
) {
	encoded, err := json.Marshal([]string(c))
	if err != nil {
		return nil, fmt.Errorf("terminal: encode startup commands: %w", err)
	}
	return string(encoded), nil
}

func (c *StoreCommands) Scan(
	src any,
) error {
	var raw []byte
	switch v := src.(type) {
	case nil:
		*c = nil
		return nil
	case string:
		raw = []byte(v)
	case []byte:
		raw = v
	default:
		return fmt.Errorf("%w: %T", errCommandsSource, src)
	}
	if err := json.Unmarshal(raw, (*[]string)(c)); err != nil {
		return fmt.Errorf("terminal: decode startup commands: %w", err)
	}
	return nil
}
