package repoimport_test

import "testing"

type insideCase struct {
	name    string
	path    string
	refused bool
}

func (c insideCase) run(t *testing.T) {
	w := newWorld()
	w.tops[c.path] = c.path
	_, err := w.add(c.path)
	if c.refused {
		requireRefusal(t, err, "Not inside this Space")
		return
	}
	if err != nil {
		t.Fatalf("err = %v", err)
	}
}

func TestAddPathMustBeInsideTheSpace(t *testing.T) {
	tests := []insideCase{
		{name: "the root", path: "/work"},
		{name: "below the root", path: "/work/app"},
		{name: "beside the root", path: "/workshop/app", refused: true},
		{name: "elsewhere", path: "/elsewhere/app", refused: true},
		{name: "above the root", path: "/", refused: true},
		{name: "a parent segment", path: "/work/../etc", refused: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.run)
	}
}
