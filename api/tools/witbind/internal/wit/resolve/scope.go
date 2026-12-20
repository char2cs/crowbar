package resolve

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/fault"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/kind"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/wit/model"
)

const witUnknownType = "unknown type %q"

type witScope struct {
	interfaceID string
	names       map[string]*model.Type
}

func (s *witScope) lookup(name string) (
	*model.Type,
	error,
) {
	target, found := s.names[name]
	if !found {
		return nil, &fault.ResolveError{Subject: s.interfaceID, Reason: fmt.Sprintf(witUnknownType, name)}
	}
	return target, nil
}

func (s *witScope) resolveInterface(iface *model.Interface) error {
	for _, definition := range iface.Types {
		if err := s.definition(definition); err != nil {
			return err
		}
	}
	for _, function := range iface.Funcs {
		if err := s.function(function); err != nil {
			return err
		}
	}
	return nil
}

func (s *witScope) definition(definition *model.Type) (err error) {
	switch definition.Kind {
	case kind.Alias:
		definition.Elem, err = s.alias(definition.Elem)
	case kind.Record:
		err = s.fields(definition.Fields)
	case kind.Variant:
		err = s.cases(definition.Cases)
	case kind.Resource:
		err = s.methods(definition.Methods)
	case kind.Primitive, kind.Named, kind.Enum, kind.Flags, kind.List, kind.Option, kind.Result, kind.Tuple, kind.Own, kind.Borrow:
		return nil
	}
	return err
}

func (s *witScope) fields(fields []model.Named) (err error) {
	for i := range fields {
		if fields[i].Type, err = s.value(fields[i].Type); err != nil {
			return err
		}
	}
	return nil
}

func (s *witScope) cases(cases []model.Case) (err error) {
	for i := range cases {
		if cases[i].Payload, err = s.value(cases[i].Payload); err != nil {
			return err
		}
	}
	return nil
}

func (s *witScope) methods(methods []*model.Func) error {
	for _, method := range methods {
		if err := s.function(method); err != nil {
			return err
		}
	}
	return nil
}

func (s *witScope) function(function *model.Func) (err error) {
	for i := range function.Params {
		if function.Params[i].Type, err = s.value(function.Params[i].Type); err != nil {
			return err
		}
	}
	function.Result, err = s.value(function.Result)
	return err
}

func (s *witScope) alias(t *model.Type) (
	*model.Type,
	error,
) {
	if t.Kind == kind.Named {
		return s.lookup(t.Name)
	}
	return s.value(t)
}

func (s *witScope) value(t *model.Type) (
	*model.Type,
	error,
) {
	if t == nil {
		return nil, nil
	}
	if t.Kind == kind.Named {
		return s.named(t)
	}
	if t.Kind == kind.Own || t.Kind == kind.Borrow {
		return s.handle(t)
	}
	return s.compound(t)
}

func (s *witScope) named(t *model.Type) (
	*model.Type,
	error,
) {
	target, err := s.lookup(t.Name)
	if err != nil || target.Kind != kind.Resource {
		return target, err
	}
	return &model.Type{Kind: kind.Own, Elem: target}, nil
}

func (s *witScope) handle(t *model.Type) (
	resolved *model.Type,
	err error,
) {
	t.Elem, err = s.alias(t.Elem)
	return t, err
}

func (s *witScope) compound(t *model.Type) (
	resolved *model.Type,
	err error,
) {
	switch t.Kind {
	case kind.List, kind.Option:
		t.Elem, err = s.value(t.Elem)
	case kind.Result:
		err = s.result(t)
	case kind.Tuple:
		err = s.tuple(t)
	case kind.Primitive, kind.Named, kind.Alias, kind.Record, kind.Variant, kind.Enum, kind.Flags, kind.Resource, kind.Own, kind.Borrow:
		return t, nil
	}
	return t, err
}

func (s *witScope) result(t *model.Type) (err error) {
	if t.Ok, err = s.value(t.Ok); err != nil {
		return err
	}
	t.Err, err = s.value(t.Err)
	return err
}

func (s *witScope) tuple(t *model.Type) (err error) {
	for i := range t.Elems {
		if t.Elems[i], err = s.value(t.Elems[i]); err != nil {
			return err
		}
	}
	return nil
}
