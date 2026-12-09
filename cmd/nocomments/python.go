package main

import "regexp"

var pythonToolDirective = regexp.MustCompile(`^#\s*(noqa\b|type:|pylint:|mypy:|ruff:|fmt:|pragma:|-\*-\s*coding)`)

func scanPython(src []byte) []comment {
	c := newCursor(src)
	c.shebang()
	for !c.eof() {
		switch ch := c.peek(0); ch {
		case '#':
			c.lineComment()
		case '"', '\'':
			pythonString(&c, ch)
		default:
			c.advance()
		}
	}
	return c.out
}

func pythonAllowed(c comment, _ *comment) bool {
	return c.directive || pythonToolDirective.MatchString(c.text)
}

func pythonString(c *cursor, q byte) {
	triple := string([]byte{q, q, q})
	if !c.at(triple) {
		c.quoted(q, true)
		return
	}
	c.advanceN(3)
	for !c.eof() {
		switch {
		case c.peek(0) == '\\':
			c.advanceN(2)
		case c.at(triple):
			c.advanceN(3)
			return
		default:
			c.advance()
		}
	}
}
