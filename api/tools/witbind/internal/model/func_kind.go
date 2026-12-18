package model

type FuncKind int

const (
	FuncFree FuncKind = iota
	FuncMethod
	FuncStatic
	FuncConstructor
)
