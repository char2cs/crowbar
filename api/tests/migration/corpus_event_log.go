package migration

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/google/uuid"
)

const (
	aggregatePrefix = "events:"
	firstVersion    = 1
	eventColumns    = "aggregate_id, version, data"
)

func eventLogTables() []string {
	return []string{
		`CREATE TABLE events (aggregate_id text, version integer, data blob NOT NULL, PRIMARY KEY (aggregate_id, version))`,
		`CREATE TABLE receipts (
		command_id TEXT PRIMARY KEY,
		accepted INTEGER NOT NULL,
		aggregate_id TEXT NOT NULL,
		event_id TEXT NOT NULL,
		version INTEGER NOT NULL,
		rejection TEXT NOT NULL
	)`,
		`CREATE TABLE deliveries (
		seq INTEGER PRIMARY KEY AUTOINCREMENT,
		aggregate_id TEXT NOT NULL,
		version INTEGER NOT NULL,
		UNIQUE(aggregate_id, version)
	)`,
	}
}

func snapshotTables() []string {
	return []string{
		`CREATE TABLE snapshots (aggregate_id text, version integer NOT NULL, data blob NOT NULL, PRIMARY KEY (aggregate_id))`,
	}
}

func createdPatches(
	value any,
) (
	ops []map[string]any,
	err error,
) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("corpus: marshal %T: %w", value, err)
	}
	var fields map[string]json.RawMessage
	if err = json.Unmarshal(data, &fields); err != nil {
		return nil, fmt.Errorf("corpus: split %T: %w", value, err)
	}
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		ops = append(ops, map[string]any{"op": "add", "path": "/" + name, "value": fields[name]})
	}
	return ops, nil
}

func eventRow(
	aggregate string,
	name string,
	schema int,
	version int64,
	at time.Time,
	patches []map[string]any,
) (
	row []any,
	err error,
) {
	stream := aggregatePrefix + aggregate
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s/%s/%d", stream, name, version)))
	data, err := json.Marshal(map[string]any{
		"id":             uuid.UUID(sum[:16]).String(),
		"event_name":     name,
		"version":        version,
		"schema_version": schema,
		"occurred_at":    at,
		"patches":        patches,
	})
	if err != nil {
		return nil, fmt.Errorf("corpus: marshal event %s: %w", name, err)
	}
	return []any{stream, version, data}, nil
}

func createdRow(
	aggregate string,
	name string,
	schema int,
	at time.Time,
	value any,
) (
	row []any,
	err error,
) {
	patches, err := createdPatches(value)
	if err != nil {
		return nil, err
	}
	return eventRow(aggregate, name, schema, firstVersion, at, patches)
}
