package main

type WitFuncKind int

const (
	WitFuncFree WitFuncKind = iota
	WitFuncMethod
	WitFuncStatic
	WitFuncConstructor
)
