package model

import "time"

const (
	ProcessesPerExtension = 4
	ProcessesTotal        = 16

	DefaultProcessTimeout = 10 * time.Minute
	MaxProcessTimeout     = 30 * time.Minute

	ProcessChildBuffer = 1 * mib
	ProcessCallOutput  = 8 * mib

	FSReadMax = 4 * mib

	DefaultFetchTimeout = 30 * time.Second
	MaxFetchTimeout     = 5 * time.Minute
	FetchBodyMax        = 16 * mib
)
