package model

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Spec struct {
	Owner    domain.ExtensionID
	Template string
	Program  string
	Args     []string
	Dir      string
	Roots    []string
	Env      []string
	Stdin    []byte
	Timeout  time.Duration
	Origin   domain.Origin
	TraceID  domain.TraceID
}

type Command struct {
	Program     string
	DenyArgs    []string
	AllowConfig []string
	Env         []string
}

type Variable struct {
	Name  string
	Value string
}

type Limits struct {
	PerOwner       int
	Total          int
	ChildBuffer    int
	CallOutput     int
	DefaultTimeout time.Duration
	MaxTimeout     time.Duration
	Grace          time.Duration
	DrainWait      time.Duration
}
