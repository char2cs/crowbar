package cli

import "strings"

// Records splits git output, copying each record out: TinyGo's collector walks
// back to the start of the string for every pointer held into the middle of one.
func Records(
	output string,
	separator string,
) (
	records []string,
) {
	records = []string{}
	for record := range strings.SplitSeq(output, separator) {
		records = append(records, strings.Clone(record))
	}
	return records
}
