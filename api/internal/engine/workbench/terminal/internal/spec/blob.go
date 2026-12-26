package spec

import (
	"bytes"
	"fmt"
)

const (
	blobHeaderScan   = "CRWB1 %d %d %d %d"
	blobHeaderLine   = blobHeaderScan + "\n"
	blobHeaderFields = 4
	mainScreenBit    = 0
	altScreenBit     = 1
)

func ParseBlob(
	blob []byte,
) (
	header Size,
	body []byte,
) {
	nl := bytes.IndexByte(blob, '\n')
	if nl < 0 {
		return Size{}, nil
	}
	var alt int
	n, err := fmt.Sscanf(string(blob[:nl]), blobHeaderScan, &header.Cols, &header.Rows, &alt, &header.ScrollbackLines)
	if err != nil || n != blobHeaderFields {
		return Size{}, nil
	}
	return header, blob[nl+1:]
}

func Header(
	cols int,
	rows int,
	scrollbackLines int,
) string {
	return headerLine(cols, rows, mainScreenBit, scrollbackLines)
}

func AltHeader(
	cols int,
	rows int,
	scrollbackLines int,
) string {
	return headerLine(cols, rows, altScreenBit, scrollbackLines)
}

func headerLine(
	cols int,
	rows int,
	altBit int,
	scrollbackLines int,
) string {
	return fmt.Sprintf(blobHeaderLine, cols, rows, altBit, scrollbackLines)
}
