package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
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

type emitter interface {
	record(out io.Writer, row map[string]string) error
	table(out io.Writer, rows []map[string]string) error
}

type jsonEmitter struct{}

type textEmitter struct {
	local *extension.Local
}

func (jsonEmitter) record(
	out io.Writer,
	row map[string]string,
) error {
	return json.NewEncoder(out).Encode(row)
}

func (jsonEmitter) table(
	out io.Writer,
	rows []map[string]string,
) error {
	return json.NewEncoder(out).Encode(rows)
}

func (textEmitter) record(
	out io.Writer,
	row map[string]string,
) error {
	_, err := fmt.Fprintln(out, strings.Join(strings.Fields(row[keyID]+" "+row[keyVersion]+" "+row[keyState]), " "))
	return err
}

func (e textEmitter) author(
	id domain.ExtensionID,
) (
	author string,
) {
	author, err := e.local.Author(id)
	if err != nil {
		return ""
	}
	return author
}

func (e textEmitter) table(
	out io.Writer,
	rows []map[string]string,
) error {
	var text strings.Builder
	grid := tabwriter.NewWriter(&text, 0, 0, tablePadding, ' ', 0)
	if _, err := fmt.Fprintln(grid, listHeader); err != nil {
		return err
	}
	for _, row := range rows {
		author := e.author(domain.ExtensionID(row[keyID]))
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
		return extension.ExitOf(err.Error())
	}
}

func usage(
	err error,
) error {
	return fmt.Errorf("%w: %w", errUsage, err)
}
