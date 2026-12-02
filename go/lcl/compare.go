package lcl

import (
	"fmt"
	"math/big"
	"strings"
)

// Comparison operator spellings.
const (
	cmpEq    = "=="
	cmpNe    = "!="
	cmpLt    = "<"
	cmpLe    = "<="
	cmpGt    = ">"
	cmpGe    = ">="
	cmpIn    = "in"
	cmpNotIn = "not in"
	cmpIs    = "is"
	cmpIsNot = "is not"
)

// pyEq implements Python's == between two values.
func pyEq(a, b Value) bool {
	if isNumber(a) && isNumber(b) {
		c, unordered := cmpNumbers(a, b)
		return !unordered && c == 0
	}
	switch x := a.(type) {
	case nil:
		return b == nil
	case string:
		y, ok := b.(string)
		return ok && x == y
	case *List:
		y, ok := b.(*List)
		if ok && x == y {
			return true
		}
		if !ok || len(x.Items) != len(y.Items) {
			return false
		}
		for i := range x.Items {
			if !pyEq(x.Items[i], y.Items[i]) {
				return false
			}
		}
		return true
	case *Dict:
		y, ok := b.(*Dict)
		if ok && x == y {
			return true
		}
		if !ok || x.Len() != y.Len() {
			return false
		}
		for _, k := range x.keys {
			yv, found := y.Get(k)
			if !found || !pyEq(x.vals[k], yv) {
				return false
			}
		}
		return true
	case *funcValue:
		y, ok := b.(*funcValue)
		return ok && x.name == y.name
	}
	return false
}

// pyOrder implements <, <=, > and >= with Python semantics, including the TypeError for unsupported operands.
func pyOrder(op string, a, b Value) (bool, error) {
	if isNumber(a) && isNumber(b) {
		c, unordered := cmpNumbers(a, b)
		if unordered {
			return false, nil
		}
		return orderResult(op, c), nil
	}
	switch x := a.(type) {
	case string:
		if y, ok := b.(string); ok {
			return orderResult(op, strings.Compare(x, y)), nil
		}
	case *List:
		if y, ok := b.(*List); ok {
			return orderLists(op, x, y)
		}
	}
	return false, fmt.Errorf("'%s' not supported between instances of '%s' and '%s'", op, typeName(a), typeName(b))
}

func orderResult(op string, c int) bool {
	switch op {
	case cmpLt:
		return c < 0
	case cmpLe:
		return c <= 0
	case cmpGt:
		return c > 0
	}
	return c >= 0
}

// orderLists compares two lists lexicographically.
func orderLists(op string, a, b *List) (bool, error) {
	for i := 0; i < len(a.Items) && i < len(b.Items); i++ {
		if !pyEq(a.Items[i], b.Items[i]) {
			return pyOrder(op, a.Items[i], b.Items[i])
		}
	}
	return orderResult(op, cmpInts(len(a.Items), len(b.Items))), nil
}

func cmpInts(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// unhashableError is the TypeError raised when a list or dict is used as a dict key.
func unhashableError(v Value) error {
	return fmt.Errorf("cannot use '%s' as a dict key (unhashable type: '%s')", typeName(v), typeName(v))
}

// isUnhashable reports whether v is a list or dict.
func isUnhashable(v Value) bool {
	switch v.(type) {
	case *List, *Dict:
		return true
	}
	return false
}

// dictLookup mirrors dict.get(key): unhashable keys raise, non-string keys are simply absent.
func dictLookup(d *Dict, key Value) (Value, bool, error) {
	if isUnhashable(key) {
		return nil, false, unhashableError(key)
	}
	s, ok := key.(string)
	if !ok {
		return nil, false, nil
	}
	v, found := d.Get(s)
	return v, found, nil
}

// pyIn implements `item in container`.
func pyIn(item, container Value) (bool, error) {
	switch c := container.(type) {
	case string:
		s, ok := item.(string)
		if !ok {
			return false, fmt.Errorf("'in <string>' requires string as left operand, not %s", typeName(item))
		}
		return strings.Contains(c, s), nil
	case *List:
		for _, it := range c.Items {
			if pyEq(it, item) {
				return true, nil
			}
		}
		return false, nil
	case *Dict:
		_, found, err := dictLookup(c, item)
		return found, err
	}
	return false, fmt.Errorf("argument of type '%s' is not a container or iterable", typeName(container))
}

// pyIs approximates Python's identity test.
func pyIs(a, b Value) bool {
	switch x := a.(type) {
	case nil:
		return b == nil
	case bool:
		y, ok := b.(bool)
		return ok && x == y
	case *big.Int:
		y, ok := b.(*big.Int)
		return ok && x.IsInt64() && y.IsInt64() && x.Int64() == y.Int64() && x.Int64() >= -5 && x.Int64() <= 256
	case *List:
		y, ok := b.(*List)
		return ok && x == y
	case *Dict:
		y, ok := b.(*Dict)
		return ok && x == y
	case *funcValue:
		y, ok := b.(*funcValue)
		return ok && x.name == y.name
	}
	return false
}

// compareOp evaluates one comparison operator.
func compareOp(op string, a, b Value) (bool, error) {
	switch op {
	case cmpEq:
		return pyEq(a, b), nil
	case cmpNe:
		return !pyEq(a, b), nil
	case cmpIs:
		return pyIs(a, b), nil
	case cmpIsNot:
		return !pyIs(a, b), nil
	case cmpIn:
		return pyIn(a, b)
	case cmpNotIn:
		r, err := pyIn(a, b)
		return !r, err
	}
	return pyOrder(op, a, b)
}
