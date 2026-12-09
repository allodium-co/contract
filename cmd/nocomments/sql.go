package main

import "regexp"

var (
	sqlToolDirective = regexp.MustCompile(`^--\s*(noqa\b|sqlfluff:|\+goose\s|\+migrate\s)`)
	sqlDollarTag     = regexp.MustCompile(`^\$([A-Za-z_][A-Za-z0-9_]*)?\$`)
)

func scanSQL(src []byte) []comment {
	c := newCursor(src)
	for !c.eof() {
		sqlStep(&c)
	}
	return c.out
}

func sqlAllowed(c comment, _ *comment) bool { return sqlToolDirective.MatchString(c.text) }

func sqlStep(c *cursor) {
	switch ch := c.peek(0); {
	case c.at("--"):
		c.lineComment()
	case c.at("/*"):
		sqlBlockComment(c)
	case ch == '\'':
		sqlString(c, isEscapeStringPrefix(c))
	case ch == '"':
		sqlString(c, false)
	case ch == '$':
		sqlDollarQuoted(c)
	default:
		c.advance()
	}
}

func isEscapeStringPrefix(c *cursor) bool {
	if c.pos == 0 || (c.src[c.pos-1] != 'E' && c.src[c.pos-1] != 'e') {
		return false
	}
	return c.pos == 1 || !isIdentByte(c.src[c.pos-2])
}

func sqlString(c *cursor, backslashEscapes bool) {
	q := c.peek(0)
	c.advance()
	for !c.eof() {
		ch := c.peek(0)
		c.advance()
		switch {
		case ch == '\\' && backslashEscapes:
			c.advance()
		case ch == q && c.peek(0) == q:
			c.advance()
		case ch == q:
			return
		}
	}
}

func sqlBlockComment(c *cursor) {
	start, line := c.pos, c.line
	depth := 0
	for !c.eof() {
		switch {
		case c.at("/*"):
			depth++
			c.advanceN(2)
		case c.at("*/"):
			c.advanceN(2)
			if depth--; depth == 0 {
				c.emit(start, line)
				return
			}
		default:
			c.advance()
		}
	}
	c.emit(start, line)
}

func sqlDollarQuoted(c *cursor) {
	tag := sqlDollarTag.FindString(c.restOfLine())
	if tag == "" || (c.pos > 0 && isIdentByte(c.src[c.pos-1])) {
		c.advance()
		return
	}
	c.advanceN(len(tag))
	c.until(tag)
}
