package semtok

const unstyledType = 26

func TokenTypes() []string {
	return []string{
		"namespace", "type", "class", "enum", "interface", "struct", "typeParameter",
		"parameter", "variable", "property", "enumMember", "event", "function",
		"method", "macro", "keyword", "modifier", "comment", "string", "number",
		"regexp", "operator", "decorator", "label", "tag", "attribute",
	}
}

func TokenModifiers() []string {
	return []string{
		"readonly", "declaration", "definition", "static", "deprecated", "abstract",
		"async", "modification", "documentation", "defaultLibrary",
	}
}

func typeAliases() map[string]string {
	return map[string]string{
		"builtinType":      "type",
		"typeAlias":        "type",
		"concept":          "type",
		"union":            "struct",
		"trait":            "interface",
		"record":           "class",
		"recordComponent":  "property",
		"annotation":       "decorator",
		"annotationMember": "method",
		"builtinAttribute": "attribute",
		"derive":           "decorator",
		"lifetime":         "typeParameter",
		"constParameter":   "typeParameter",
		"selfKeyword":      "keyword",
		"selfTypeKeyword":  "keyword",
		"boolean":          "keyword",
		"toolModule":       "namespace",
	}
}

func modifierAliases() map[string]string {
	return map[string]string{
		"constant": "readonly",
		"library":  "defaultLibrary",
	}
}

func typeTable(
	serverTypes []string,
) (table []uint32) {
	canonical := typeIndexes()
	aliases := typeAliases()
	table = make([]uint32, len(serverTypes))
	for i, name := range serverTypes {
		if alias, ok := aliases[name]; ok {
			name = alias
		}
		index, ok := canonical[name]
		if !ok {
			index = unstyledType
		}
		table[i] = index
	}
	return table
}

func typeIndexes() (indexes map[string]uint32) {
	indexes = make(map[string]uint32)
	var next uint32
	for _, name := range TokenTypes() {
		indexes[name] = next
		next++
	}
	return indexes
}

func modifierTable(
	serverModifiers []string,
) (table []uint32) {
	canonical := modifierBits()
	aliases := modifierAliases()
	table = make([]uint32, len(serverModifiers))
	for i, name := range serverModifiers {
		if alias, ok := aliases[name]; ok {
			name = alias
		}
		table[i] = canonical[name]
	}
	return table
}

func modifierBits() (bits map[string]uint32) {
	bits = make(map[string]uint32)
	bit := uint32(1)
	for _, name := range TokenModifiers() {
		bits[name] = bit
		bit <<= 1
	}
	return bits
}
