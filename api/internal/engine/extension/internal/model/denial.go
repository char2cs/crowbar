package model

type Denial interface {
	error
	denial()
}
