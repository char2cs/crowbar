package model

type Report int

const (
	ReportChanges Report = iota
	ReportStale
)
