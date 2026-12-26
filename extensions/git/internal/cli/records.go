package cli

import "strings"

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
