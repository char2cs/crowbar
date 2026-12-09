package forge

import (
	"hash/fnv"
	"unicode"
)

const unnamedLabel = "?"

type Tile struct {
	Label string
	Color string
}

func TileOf(name string) Tile {
	return Tile{Label: tileLabel(name), Color: tileColor(name)}
}

func tileLabel(name string) string {
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return string(unicode.ToUpper(r))
		}
	}
	return unnamedLabel
}

func tileColor(name string) string {
	colors := palette()
	hash := fnv.New32a()
	if _, err := hash.Write([]byte(name)); err != nil {
		return colors[0]
	}
	return colors[hash.Sum32()%uint32(len(colors))]
}

func palette() [8]string {
	return [8]string{
		"avatar-rose",
		"avatar-amber",
		"avatar-emerald",
		"avatar-cyan",
		"avatar-indigo",
		"avatar-violet",
		"avatar-slate",
		"avatar-pink",
	}
}
