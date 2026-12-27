package command

const (
	specGroupBytes = 96 * 1024
	specSeparator  = 1
)

func SpecGroups(paths []string) (groups [][]string) {
	used := specGroupBytes
	for _, path := range paths {
		spec := LiteralPathspec + path
		used += len(spec) + specSeparator
		if used > specGroupBytes {
			groups = append(groups, nil)
			used = len(spec) + specSeparator
		}
		last := len(groups) - 1
		groups[last] = append(groups[last], spec)
	}
	return groups
}
