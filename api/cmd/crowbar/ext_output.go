package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/char2cs/crowbar/api/internal/engine/extension/local"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	exitUsage       = 2
	exitUnreachable = 19
	listHeader      = "ID\tVERSION\tAUTHOR\tSTATE"
	tablePadding    = 2
	keyID           = "id"
	keyVersion      = "version"
	keyState        = "state"
)

func jsonEmitter() emitter {
	return emitter{record: jsonRecord, table: jsonTable}
}

func textEmitter(
	local local.Local,
) emitter {
	return emitter{
		record: textRecord,
		table: func(
			out io.Writer,
			rows []map[string]string,
		) error {
			return textTable(local, out, rows)
		},
	}
}

func jsonRecord(
	out io.Writer,
	row map[string]string,
) error {
	return json.NewEncoder(out).Encode(row)
}

func jsonTable(
	out io.Writer,
	rows []map[string]string,
) error {
	return json.NewEncoder(out).Encode(rows)
}

func textRecord(
	out io.Writer,
	row map[string]string,
) error {
	_, err := fmt.Fprintln(out, strings.Join(strings.Fields(row[keyID]+" "+row[keyVersion]+" "+row[keyState]), " "))
	return err
}

func authorOf(
	local local.Local,
	id extension.ID,
) (
	author string,
) {
	author, err := local.Queueing.Author(id)
	if err != nil {
		return ""
	}
	return author
}

func textTable(
	local local.Local,
	out io.Writer,
	rows []map[string]string,
) error {
	var text strings.Builder
	grid := tabwriter.NewWriter(&text, 0, 0, tablePadding, ' ', 0)
	if _, err := fmt.Fprintln(grid, listHeader); err != nil {
		return err
	}
	for _, row := range rows {
		author := authorOf(local, extension.ID(row[keyID]))
		if _, err := fmt.Fprintf(grid, "%s\t%s\t%s\t%s\n", row[keyID], row[keyVersion], author, row[keyState]); err != nil {
			return err
		}
	}
	if err := grid.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintln(out, strings.TrimSuffix(text.String(), "\n"))
	return err
}

func summary(
	id string,
	version string,
	state string,
) map[string]string {
	return map[string]string{keyID: id, keyVersion: version, keyState: state}
}

func (d ext) report(
	id string,
	version string,
	state string,
) error {
	return d.emit.record(d.out, summary(id, version, state))
}

func exitCodeOf(
	err error,
) int {
	switch {
	case errors.Is(err, errUsage):
		return exitUsage
	case errors.Is(err, errUnreachable):
		return exitUnreachable
	default:
		return registry.ExitOf(err.Error())
	}
}

func usage(
	err error,
) error {
	return fmt.Errorf("%w: %w", errUsage, err)
}
