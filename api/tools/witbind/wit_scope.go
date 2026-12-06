package witbind

import "fmt"

const witUnknownType = "unknown type %q"

type witScope struct {
	interfaceID string
	names       map[string]*WitType
}

func (s *witScope) lookup(name string) (
	*WitType,
	error,
) {
	target, found := s.names[name]
	if !found {
		return nil, &WitResolveError{Subject: s.interfaceID, Reason: fmt.Sprintf(witUnknownType, name)}
	}
	return target, nil
}

func (s *witScope) resolveInterface(iface *WitInterface) error {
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

func (s *witScope) definition(definition *WitType) (err error) {
	switch definition.Kind {
	case WitKindAlias:
		definition.Elem, err = s.alias(definition.Elem)
	case WitKindRecord:
		err = s.fields(definition.Fields)
	case WitKindVariant:
		err = s.cases(definition.Cases)
	case WitKindResource:
		err = s.methods(definition.Methods)
	case WitKindPrimitive, WitKindNamed, WitKindEnum, WitKindFlags, WitKindList, WitKindOption, WitKindResult, WitKindTuple, WitKindOwn, WitKindBorrow:
		return nil
	}
	return err
}

func (s *witScope) fields(fields []WitField) (err error) {
	for i := range fields {
		if fields[i].Type, err = s.value(fields[i].Type); err != nil {
			return err
		}
	}
	return nil
}

func (s *witScope) cases(cases []WitCase) (err error) {
	for i := range cases {
		if cases[i].Payload, err = s.value(cases[i].Payload); err != nil {
			return err
		}
	}
	return nil
}

func (s *witScope) methods(methods []*WitFunc) error {
	for _, method := range methods {
		if err := s.function(method); err != nil {
			return err
		}
	}
	return nil
}

func (s *witScope) function(function *WitFunc) (err error) {
	for i := range function.Params {
		if function.Params[i].Type, err = s.value(function.Params[i].Type); err != nil {
			return err
		}
	}
	function.Result, err = s.value(function.Result)
	return err
}

func (s *witScope) alias(t *WitType) (
	*WitType,
	error,
) {
	if t.Kind == WitKindNamed {
		return s.lookup(t.Name)
	}
	return s.value(t)
}

func (s *witScope) value(t *WitType) (
	*WitType,
	error,
) {
	if t == nil {
		return nil, nil
	}
	if t.Kind == WitKindNamed {
		return s.named(t)
	}
	if t.Kind == WitKindOwn || t.Kind == WitKindBorrow {
		return s.handle(t)
	}
	return s.compound(t)
}

func (s *witScope) named(t *WitType) (
	*WitType,
	error,
) {
	target, err := s.lookup(t.Name)
	if err != nil || target.Kind != WitKindResource {
		return target, err
	}
	return &WitType{Kind: WitKindOwn, Elem: target}, nil
}

func (s *witScope) handle(t *WitType) (
	resolved *WitType,
	err error,
) {
	t.Elem, err = s.alias(t.Elem)
	return t, err
}

func (s *witScope) compound(t *WitType) (
	resolved *WitType,
	err error,
) {
	switch t.Kind {
	case WitKindList, WitKindOption:
		t.Elem, err = s.value(t.Elem)
	case WitKindResult:
		err = s.result(t)
	case WitKindTuple:
		err = s.tuple(t)
	case WitKindPrimitive, WitKindNamed, WitKindAlias, WitKindRecord, WitKindVariant, WitKindEnum, WitKindFlags, WitKindResource, WitKindOwn, WitKindBorrow:
		return t, nil
	}
	return t, err
}

func (s *witScope) result(t *WitType) (err error) {
	if t.Ok, err = s.value(t.Ok); err != nil {
		return err
	}
	t.Err, err = s.value(t.Err)
	return err
}

func (s *witScope) tuple(t *WitType) (err error) {
	for i := range t.Elems {
		if t.Elems[i], err = s.value(t.Elems[i]); err != nil {
			return err
		}
	}
	return nil
}
