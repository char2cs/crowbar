package lexer

const escape = '\\'

type Scanner func(src []byte) []int
