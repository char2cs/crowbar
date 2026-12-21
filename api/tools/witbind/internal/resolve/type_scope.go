package resolve

import (
	"fmt"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/contract"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/model"
)

const witUnknownType = "unknown type %q"

type typeScope struct {
	interfaceID string
	names       map[string]*model.Type
}

func (s *typeScope) lookup(name string) (
	*model.Type,
	error,
) {
	target, found := s.names[name]
	if !found {
		return nil, &contract.ResolveError{Subject: s.interfaceID, Reason: fmt.Sprintf(witUnknownType, name)}
	}
	return target, nil
}

func (s *typeScope) resolveInterface(iface *model.Interface) error {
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

func (s *typeScope) definition(definition *model.Type) (err error) {
	switch definition.Kind {
	case model.KindAlias:
		definition.Elem, err = s.alias(definition.Elem)
	case model.KindRecord:
		err = s.fields(definition.Fields)
	case model.KindVariant:
		err = s.cases(definition.Cases)
	case model.KindResource:
		err = s.methods(definition.Methods)
	case model.KindPrimitive, model.KindNamed, model.KindEnum, model.KindFlags, model.KindList, model.KindOption, model.KindResult, model.KindTuple, model.KindOwn, model.KindBorrow:
		return nil
	}
	return err
}

func (s *typeScope) fields(fields []model.Field) (err error) {
	for i := range fields {
		if fields[i].Type, err = s.value(fields[i].Type); err != nil {
			return err
		}
	}
	return nil
}

func (s *typeScope) cases(cases []model.Case) (err error) {
	for i := range cases {
		if cases[i].Payload, err = s.value(cases[i].Payload); err != nil {
			return err
		}
	}
	return nil
}

func (s *typeScope) methods(methods []*model.Func) error {
	for _, method := range methods {
		if err := s.function(method); err != nil {
			return err
		}
	}
	return nil
}

func (s *typeScope) function(function *model.Func) (err error) {
	for i := range function.Params {
		if function.Params[i].Type, err = s.value(function.Params[i].Type); err != nil {
			return err
		}
	}
	function.Result, err = s.value(function.Result)
	return err
}

func (s *typeScope) alias(t *model.Type) (
	*model.Type,
	error,
) {
	if t.Kind == model.KindNamed {
		return s.lookup(t.Name)
	}
	return s.value(t)
}

func (s *typeScope) value(t *model.Type) (
	*model.Type,
	error,
) {
	if t == nil {
		return nil, nil
	}
	if t.Kind == model.KindNamed {
		return s.named(t)
	}
	if t.Kind == model.KindOwn || t.Kind == model.KindBorrow {
		return s.handle(t)
	}
	return s.compound(t)
}

func (s *typeScope) named(t *model.Type) (
	*model.Type,
	error,
) {
	target, err := s.lookup(t.Name)
	if err != nil || target.Kind != model.KindResource {
		return target, err
	}
	return &model.Type{Kind: model.KindOwn, Elem: target}, nil
}

func (s *typeScope) handle(t *model.Type) (
	resolved *model.Type,
	err error,
) {
	t.Elem, err = s.alias(t.Elem)
	return t, err
}

func (s *typeScope) compound(t *model.Type) (
	resolved *model.Type,
	err error,
) {
	switch t.Kind {
	case model.KindList, model.KindOption:
		t.Elem, err = s.value(t.Elem)
	case model.KindResult:
		err = s.result(t)
	case model.KindTuple:
		err = s.tuple(t)
	case model.KindPrimitive, model.KindNamed, model.KindAlias, model.KindRecord, model.KindVariant, model.KindEnum, model.KindFlags, model.KindResource, model.KindOwn, model.KindBorrow:
		return t, nil
	}
	return t, err
}

func (s *typeScope) result(t *model.Type) (err error) {
	if t.Ok, err = s.value(t.Ok); err != nil {
		return err
	}
	t.Err, err = s.value(t.Err)
	return err
}

func (s *typeScope) tuple(t *model.Type) (err error) {
	for i := range t.Elems {
		if t.Elems[i], err = s.value(t.Elems[i]); err != nil {
			return err
		}
	}
	return nil
}
