package main

import (
	"bytes"
	"strings"
)

type comment struct {
	line       int
	text       string
	standalone bool
	directive  bool
}

type cursor struct {
	src  []byte
	pos  int
	end  int
	line int
	out  []comment
}

func newCursor(src []byte) cursor {
	return cursor{src: src, end: len(src), line: 1}
}

func (c *cursor) span(start, end, line int) cursor {
	return cursor{src: c.src, pos: start, end: end, line: line}
}

func (c *cursor) eof() bool { return c.pos >= c.end }

func (c *cursor) peek(off int) byte {
	if i := c.pos + off; i >= 0 && i < c.end {
		return c.src[i]
	}
	return 0
}

func (c *cursor) prev() byte {
	if c.pos == 0 {
		return '\n'
	}
	return c.src[c.pos-1]
}

func (c *cursor) at(s string) bool {
	return c.pos+len(s) <= c.end && bytes.HasPrefix(c.src[c.pos:c.end], []byte(s))
}

func (c *cursor) advance() {
	if c.eof() {
		return
	}
	if c.src[c.pos] == '\n' {
		c.line++
	}
	c.pos++
}

func (c *cursor) advanceN(n int) {
	for range n {
		c.advance()
	}
}

func (c *cursor) toEOL() {
	for !c.eof() && c.src[c.pos] != '\n' {
		c.pos++
	}
}

func (c *cursor) skipLine() {
	c.toEOL()
	c.advance()
}

func (c *cursor) until(delim string) {
	for !c.eof() {
		if c.at(delim) {
			c.advanceN(len(delim))
			return
		}
		c.advance()
	}
}

func (c *cursor) restOfLine() string {
	i := c.pos
	for i < c.end && c.src[i] != '\n' {
		i++
	}
	return string(c.src[c.pos:i])
}

func (c *cursor) emit(start, line int) {
	c.out = append(c.out, comment{
		line:       line,
		text:       strings.TrimRight(string(c.src[start:c.pos]), " \t\r"),
		standalone: onlySpaceBefore(c.src, start),
	})
}

func (c *cursor) emitDirective(start, line int) {
	c.emit(start, line)
	c.out[len(c.out)-1].directive = true
}

func (c *cursor) lineComment() {
	start, line := c.pos, c.line
	c.toEOL()
	c.emit(start, line)
}

func (c *cursor) blockComment(open, closer string) {
	start, line := c.pos, c.line
	c.advanceN(len(open))
	c.until(closer)
	c.emit(start, line)
}

func (c *cursor) shebang() {
	if c.pos == 0 && c.at("#!") {
		start := c.pos
		c.toEOL()
		c.emitDirective(start, 1)
	}
}

func (c *cursor) quoted(q byte, stopAtNewline bool) {
	c.advance()
	for !c.eof() {
		ch := c.peek(0)
		switch {
		case ch == '\\':
			c.advanceN(2)
		case ch == q:
			c.advance()
			return
		case ch == '\n' && stopAtNewline:
			return
		default:
			c.advance()
		}
	}
}

func onlySpaceBefore(src []byte, i int) bool {
	for j := i - 1; j >= 0 && src[j] != '\n'; j-- {
		if src[j] != ' ' && src[j] != '\t' {
			return false
		}
	}
	return true
}

func isSpace(ch byte) bool { return ch == ' ' || ch == '\t' || ch == '\r' }

func isSpaceOrEOL(ch byte) bool { return isSpace(ch) || ch == '\n' || ch == 0 }

func isIdentByte(ch byte) bool {
	return ch == '_' || ch >= 0x80 || ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z') || ('0' <= ch && ch <= '9')
}

func isDigit(ch byte) bool { return '0' <= ch && ch <= '9' }
