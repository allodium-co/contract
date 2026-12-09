package main

func (c *cursor) templateAction(commentIsDirective bool) {
	if c.at("{{/*") || c.at("{{- /*") {
		start, line := c.pos, c.line
		c.until("*/")
		for c.peek(0) == ' ' || c.peek(0) == '-' {
			c.advance()
		}
		if c.at("}}") {
			c.advanceN(2)
		}
		c.emit(start, line)
		c.out[len(c.out)-1].directive = commentIsDirective
		return
	}
	c.advanceN(2)
	for !c.eof() {
		switch {
		case c.at("}}"):
			c.advanceN(2)
			return
		case c.peek(0) == '"' || c.peek(0) == '\'':
			c.quoted(c.peek(0), true)
		case c.peek(0) == '`':
			c.quoted('`', false)
		default:
			c.advance()
		}
	}
}
