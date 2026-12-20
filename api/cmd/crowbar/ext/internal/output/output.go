package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

const (
	listHeader   = "ID\tVERSION\tAUTHOR\tSTATE"
	tablePadding = 2
	keyID        = "id"
	keyVersion   = "version"
	keyState     = "state"
)

func JSON() Emitter {
	return Emitter{Record: jsonRecord, Table: jsonTable}
}

func Text(
	local *extension.Local,
) Emitter {
	return Emitter{
		Record: textRecord,
		Table: func(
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
	local *extension.Local,
	id domainextension.ID,
) (
	author string,
) {
	author, err := local.Author(id)
	if err != nil {
		return ""
	}
	return author
}

func textTable(
	local *extension.Local,
	out io.Writer,
	rows []map[string]string,
) error {
	var text strings.Builder
	grid := tabwriter.NewWriter(&text, 0, 0, tablePadding, ' ', 0)
	if _, err := fmt.Fprintln(grid, listHeader); err != nil {
		return err
	}
	for _, row := range rows {
		author := authorOf(local, domainextension.ID(row[keyID]))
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

func Summary(
	id string,
	version string,
	state string,
) map[string]string {
	return map[string]string{keyID: id, keyVersion: version, keyState: state}
}
