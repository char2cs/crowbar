package offer

import (
	"fmt"
	"strings"

	"rsc.io/qr"
)

const (
	darkModule  = '1'
	lightModule = '0'
)

func picture(
	text string,
) (
	rows []string,
	err error,
) {
	code, err := qr.Encode(text, qr.M)
	if err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}
	rows = make([]string, code.Size)
	for y := range rows {
		rows[y] = row(code, y)
	}
	return rows, nil
}

func row(
	code *qr.Code,
	y int,
) string {
	var modules strings.Builder
	for x := range code.Size {
		if code.Black(x, y) {
			modules.WriteByte(darkModule)
			continue
		}
		modules.WriteByte(lightModule)
	}
	return modules.String()
}
