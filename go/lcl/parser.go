package lcl

import "strings"

// parser is a recursive-descent parser for the supported Python expression subset.
type parser struct {
	lx  *lexer
	cur token
}

// parseScript parses a script as a single Python expression, like eval() does.
func parseScript(src string) (node, error) {
	p := &parser{lx: newLexer(src)}
	if err := p.advance(); err != nil {
		return nil, err
	}
	n, err := p.expression()
	if err != nil {
		return nil, err
	}
	for p.cur.kind == tokNewline {
		if err := p.advance(); err != nil {
			return nil, err
		}
	}
	if p.cur.kind != tokEOF {
		return nil, p.syntaxErr()
	}
	return n, nil
}

func (p *parser) advance() error {
	t, err := p.lx.next()
	if err != nil {
		return err
	}
	p.cur = t
	return nil
}

func (p *parser) syntaxErr() error {
	return &syntaxError{msg: "invalid syntax", line: p.cur.line}
}

func (p *parser) isOp(texts ...string) bool {
	if p.cur.kind != tokOp {
		return false
	}
	for _, t := range texts {
		if p.cur.text == t {
			return true
		}
	}
	return false
}

func (p *parser) isKeyword(word string) bool {
	return p.cur.kind == tokName && p.cur.text == word
}

func (p *parser) expectOp(text string) error {
	if !p.isOp(text) {
		return p.syntaxErr()
	}
	return p.advance()
}

// expression := disjunction ['if' disjunction 'else' expression]
func (p *parser) expression() (node, error) {
	body, err := p.disjunction()
	if err != nil {
		return nil, err
	}
	if !p.isKeyword("if") {
		return body, nil
	}
	if err = p.advance(); err != nil {
		return nil, err
	}
	cond, err := p.disjunction()
	if err != nil {
		return nil, err
	}
	if !p.isKeyword("else") {
		return nil, &syntaxError{msg: "expected 'else' after 'if' expression", line: p.cur.line}
	}
	if err = p.advance(); err != nil {
		return nil, err
	}
	if p.cur.kind == tokEOF || p.cur.kind == tokNewline {
		return nil, &syntaxError{msg: "expected expression after 'else', but statement is given", line: p.cur.line}
	}
	els, err := p.expression()
	if err != nil {
		return nil, err
	}
	return &ifNode{cond: cond, then: body, els: els}, nil
}

func (p *parser) disjunction() (node, error) {
	left, err := p.conjunction()
	if err != nil {
		return nil, err
	}
	for p.isKeyword("or") {
		if err = p.advance(); err != nil {
			return nil, err
		}
		right, err := p.conjunction()
		if err != nil {
			return nil, err
		}
		left = &boolNode{l: left, r: right}
	}
	return left, nil
}

func (p *parser) conjunction() (node, error) {
	left, err := p.inversion()
	if err != nil {
		return nil, err
	}
	for p.isKeyword("and") {
		if err = p.advance(); err != nil {
			return nil, err
		}
		right, err := p.inversion()
		if err != nil {
			return nil, err
		}
		left = &boolNode{isAnd: true, l: left, r: right}
	}
	return left, nil
}

func (p *parser) inversion() (node, error) {
	if p.isKeyword("not") {
		if err := p.advance(); err != nil {
			return nil, err
		}
		x, err := p.inversion()
		if err != nil {
			return nil, err
		}
		return &notNode{x: x}, nil
	}
	return p.comparison()
}

// compOp consumes a comparison operator if one is next and returns its spelling ("" when none).
func (p *parser) compOp() (string, error) {
	switch {
	case p.isOp(cmpEq, cmpNe, cmpLt, cmpLe, cmpGt, cmpGe):
		op := p.cur.text
		return op, p.advance()
	case p.isKeyword("in"):
		return cmpIn, p.advance()
	case p.isKeyword("not"):
		if err := p.advance(); err != nil {
			return "", err
		}
		if !p.isKeyword("in") {
			return "", p.syntaxErr()
		}
		return cmpNotIn, p.advance()
	case p.isKeyword("is"):
		if err := p.advance(); err != nil {
			return "", err
		}
		if p.isKeyword("not") {
			return cmpIsNot, p.advance()
		}
		return cmpIs, nil
	}
	return "", nil
}

func (p *parser) comparison() (node, error) {
	first, err := p.binary(0)
	if err != nil {
		return nil, err
	}
	var ops []string
	var rest []node
	for {
		op, err := p.compOp()
		if err != nil {
			return nil, err
		}
		if op == "" {
			break
		}
		right, err := p.binary(0)
		if err != nil {
			return nil, err
		}
		ops = append(ops, op)
		rest = append(rest, right)
	}
	if len(ops) == 0 {
		return first, nil
	}
	return &cmpNode{first: first, ops: ops, rest: rest}, nil
}

// binaryLevels lists the left-associative binary operator tiers from loosest to tightest binding.
var binaryLevels = [][]string{
	{opOr},
	{opXor},
	{opAnd},
	{opShl, opShr},
	{opAdd, opSub},
	{opMul, opDiv, opFloorDiv, opMod},
}

// binary parses the left-associative operator tier at the given level; past the last tier it parses factors.
func (p *parser) binary(level int) (node, error) {
	if level == len(binaryLevels) {
		return p.factor()
	}
	left, err := p.binary(level + 1)
	if err != nil {
		return nil, err
	}
	for p.isOp(binaryLevels[level]...) {
		op := p.cur.text
		if err = p.advance(); err != nil {
			return nil, err
		}
		right, err := p.binary(level + 1)
		if err != nil {
			return nil, err
		}
		left = &binNode{op: op, l: left, r: right}
	}
	return left, nil
}

func (p *parser) factor() (node, error) {
	if p.isOp(opAdd, opSub, opInvert) {
		op := p.cur.text
		if err := p.advance(); err != nil {
			return nil, err
		}
		x, err := p.factor()
		if err != nil {
			return nil, err
		}
		return &unaryNode{op: op, x: x}, nil
	}
	return p.power()
}

func (p *parser) power() (node, error) {
	base, err := p.primary()
	if err != nil {
		return nil, err
	}
	if !p.isOp(opPow) {
		return base, nil
	}
	if err = p.advance(); err != nil {
		return nil, err
	}
	exp, err := p.factor()
	if err != nil {
		return nil, err
	}
	return &binNode{op: opPow, l: base, r: exp}, nil
}

func (p *parser) primary() (node, error) {
	n, err := p.atom()
	if err != nil {
		return nil, err
	}
	for {
		switch {
		case p.isOp("("):
			if err = p.advance(); err != nil {
				return nil, err
			}
			args, err := p.callArgs()
			if err != nil {
				return nil, err
			}
			n = &callNode{fn: n, args: args}
		case p.isOp("."):
			return nil, &unsupportedError{what: "attribute access"}
		case p.isOp("["):
			return nil, &unsupportedError{what: "subscript"}
		default:
			return n, nil
		}
	}
}

// callArgs parses positional arguments up to and including the closing parenthesis.
func (p *parser) callArgs() ([]node, error) {
	var args []node
	for !p.isOp(")") {
		if p.isOp("*", opPow) {
			return nil, &unsupportedError{what: "argument unpacking"}
		}
		a, err := p.expression()
		if err != nil {
			return nil, err
		}
		if _, isName := a.(*nameNode); isName && p.isOp("=") {
			return nil, &unsupportedError{what: "keyword arguments"}
		}
		if p.isKeyword("for") {
			return nil, &unsupportedError{what: "generator expressions"}
		}
		args = append(args, a)
		if p.isOp(",") {
			if err = p.advance(); err != nil {
				return nil, err
			}
			continue
		}
		if !p.isOp(")") {
			return nil, p.syntaxErr()
		}
	}
	return args, p.advance()
}

func (p *parser) atom() (node, error) {
	switch p.cur.kind {
	case tokNumber:
		v := p.cur.val
		return &constNode{val: v}, p.advance()
	case tokString:
		var b strings.Builder
		for p.cur.kind == tokString {
			b.WriteString(p.cur.val.(string))
			if err := p.advance(); err != nil {
				return nil, err
			}
		}
		return &constNode{val: b.String()}, nil
	case tokName:
		return p.nameAtom()
	case tokOp:
		switch p.cur.text {
		case "(":
			return p.group()
		case "[":
			return p.listDisplay()
		case "{":
			return nil, &unsupportedError{what: "dict and set displays"}
		case "...":
			return nil, &unsupportedError{what: "Ellipsis"}
		}
	}
	return nil, p.syntaxErr()
}

func (p *parser) nameAtom() (node, error) {
	name := p.cur.text
	switch name {
	case litTrue:
		return &constNode{val: true}, p.advance()
	case litFalse:
		return &constNode{val: false}, p.advance()
	case litNone:
		return &constNode{val: nil}, p.advance()
	case "lambda", "yield", "await":
		return nil, &unsupportedError{what: name}
	}
	if keywords[name] {
		return nil, p.syntaxErr()
	}
	return &nameNode{name: name}, p.advance()
}

func (p *parser) group() (node, error) {
	if err := p.advance(); err != nil {
		return nil, err
	}
	if p.isOp(")") {
		return nil, &unsupportedError{what: "tuples"}
	}
	n, err := p.expression()
	if err != nil {
		return nil, err
	}
	if p.isOp(",") {
		return nil, &unsupportedError{what: "tuples"}
	}
	if p.isKeyword("for") {
		return nil, &unsupportedError{what: "generator expressions"}
	}
	return n, p.expectOp(")")
}

func (p *parser) listDisplay() (node, error) {
	if err := p.advance(); err != nil {
		return nil, err
	}
	var elts []node
	for !p.isOp("]") {
		e, err := p.expression()
		if err != nil {
			return nil, err
		}
		if p.isKeyword("for") {
			return nil, &unsupportedError{what: "comprehensions"}
		}
		elts = append(elts, e)
		if p.isOp(",") {
			if err = p.advance(); err != nil {
				return nil, err
			}
			continue
		}
		if !p.isOp("]") {
			return nil, p.syntaxErr()
		}
	}
	return &listNode{elts: elts}, p.advance()
}
