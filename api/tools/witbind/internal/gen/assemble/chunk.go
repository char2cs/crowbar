package assemble

import "strings"

const blockContinuation = " \t})"

func Chunks(
	source string,
	limit int,
) (chunks []string) {
	if strings.TrimSpace(source) == "" {
		return nil
	}
	var current []string
	for _, block := range genBlocks(source) {
		if len(current) > 0 && len(current)+len(block) > limit {
			chunks = append(chunks, strings.Join(current, "\n")+"\n")
			current = nil
		}
		current = append(current, block...)
	}
	if len(current) > 0 {
		chunks = append(chunks, strings.Join(current, "\n")+"\n")
	}
	return chunks
}

func genBlocks(source string) (blocks [][]string) {
	var block []string
	for _, line := range strings.Split(strings.TrimRight(source, "\n"), "\n") {
		if genStartsBlock(line, block) {
			blocks = append(blocks, block)
			block = nil
		}
		block = append(block, line)
	}
	if len(block) > 0 {
		blocks = append(blocks, block)
	}
	return blocks
}

func genStartsBlock(
	line string,
	block []string,
) bool {
	afterBlank := len(block) > 0 && block[len(block)-1] == ""
	if line == "" || !afterBlank {
		return false
	}
	return !strings.ContainsRune(blockContinuation, rune(line[0]))
}
