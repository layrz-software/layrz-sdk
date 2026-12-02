package lcl

// node is an expression tree node.
type node any

type (
	// constNode is a literal value.
	constNode struct{ val Value }
	// nameNode is a bare identifier.
	nameNode struct{ name string }
	// callNode is a function call.
	callNode struct {
		fn   node
		args []node
	}
	// unaryNode is a unary - + ~ operation.
	unaryNode struct {
		op string
		x  node
	}
	// notNode is the boolean `not`.
	notNode struct{ x node }
	// binNode is a binary arithmetic or bitwise operation.
	binNode struct {
		op   string
		l, r node
	}
	// boolNode is `and` / `or` with operand-returning semantics.
	boolNode struct {
		isAnd bool
		l, r  node
	}
	// cmpNode is a (possibly chained) comparison.
	cmpNode struct {
		first node
		ops   []string
		rest  []node
	}
	// ifNode is the conditional expression `then if cond else els`.
	ifNode struct{ cond, then, els node }
	// listNode is a list display.
	listNode struct{ elts []node }
)
