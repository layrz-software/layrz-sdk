package lcl

import "fmt"

// engine holds the per-execution context LCL functions read from.
type engine struct {
	payload         *Dict
	sensors         *Dict
	previousSensors *Dict
	assetConstants  *Dict
	customFields    *Dict
	sdkVersion      string
}

// eval evaluates an expression tree.
func (e *engine) eval(n node) (Value, error) {
	switch x := n.(type) {
	case *constNode:
		return x.val, nil
	case *nameNode:
		return e.lookup(x.name)
	case *callNode:
		return e.call(x)
	case *unaryNode:
		v, err := e.eval(x.x)
		if err != nil {
			return nil, err
		}
		return unaryOp(x.op, v)
	case *notNode:
		v, err := e.eval(x.x)
		if err != nil {
			return nil, err
		}
		return !truthy(v), nil
	case *binNode:
		return e.evalBinary(x)
	case *boolNode:
		return e.evalBool(x)
	case *cmpNode:
		return e.evalCompare(x)
	case *ifNode:
		cond, err := e.eval(x.cond)
		if err != nil {
			return nil, err
		}
		if truthy(cond) {
			return e.eval(x.then)
		}
		return e.eval(x.els)
	case *listNode:
		items := make([]Value, 0, len(x.elts))
		for _, el := range x.elts {
			v, err := e.eval(el)
			if err != nil {
				return nil, err
			}
			items = append(items, v)
		}
		return &List{Items: items}, nil
	}
	return nil, &unsupportedError{what: fmt.Sprintf("%T", n)}
}

// lookup resolves a bare name: the context dictionaries first, then LCL functions.
func (e *engine) lookup(name string) (Value, error) {
	switch name {
	case "payload":
		return e.payload, nil
	case "sensors":
		return e.sensors, nil
	case "custom_fields":
		return e.customFields, nil
	case "previous_sensors":
		return e.previousSensors, nil
	case "asset_constants":
		return e.assetConstants, nil
	}
	if _, ok := lclFunctions[name]; ok {
		return &funcValue{name: name}, nil
	}
	return nil, fmt.Errorf("name '%s' is not defined", name)
}

func (e *engine) call(c *callNode) (Value, error) {
	fn, err := e.eval(c.fn)
	if err != nil {
		return nil, err
	}
	args := make([]Value, 0, len(c.args))
	for _, a := range c.args {
		v, err := e.eval(a)
		if err != nil {
			return nil, err
		}
		args = append(args, v)
	}
	fv, ok := fn.(*funcValue)
	if !ok {
		return nil, fmt.Errorf("'%s' object is not callable", typeName(fn))
	}
	return lclFunctions[fv.name](e, args)
}

func (e *engine) evalBinary(b *binNode) (Value, error) {
	l, err := e.eval(b.l)
	if err != nil {
		return nil, err
	}
	r, err := e.eval(b.r)
	if err != nil {
		return nil, err
	}
	return binaryOp(b.op, l, r)
}

func (e *engine) evalBool(b *boolNode) (Value, error) {
	l, err := e.eval(b.l)
	if err != nil {
		return nil, err
	}
	if truthy(l) != b.isAnd {
		return l, nil
	}
	return e.eval(b.r)
}

func (e *engine) evalCompare(c *cmpNode) (Value, error) {
	left, err := e.eval(c.first)
	if err != nil {
		return nil, err
	}
	for i, op := range c.ops {
		right, err := e.eval(c.rest[i])
		if err != nil {
			return nil, err
		}
		ok, err := compareOp(op, left, right)
		if err != nil {
			return nil, err
		}
		if !ok {
			return false, nil
		}
		left = right
	}
	return true, nil
}
