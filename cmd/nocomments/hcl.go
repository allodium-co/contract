package main

import (
	"regexp"
	"strings"
)

var (
	hclToolDirective = regexp.MustCompile(`^(#|//)\s*(tflint-ignore|tfsec:ignore|trivy:ignore|checkov:skip)`)
	hclHeredocStart  = regexp.MustCompile(`^<<(-?)([A-Za-z_][A-Za-z0-9_]*)`)
)

func scanHCL(src []byte) []comment {
	c := newCursor(src)
	for !c.eof() {
		hclStep(&c)
	}
	return c.out
}

func hclAllowed(c comment, _ *comment) bool { return hclToolDirective.MatchString(c.text) }

func hclStep(c *cursor) {
	switch {
	case c.peek(0) == '#' || c.at("//"):
		c.lineComment()
	case c.at("/*"):
		c.blockComment("/*", "*/")
	case c.peek(0) == '"':
		hclString(c)
	case c.at("<<"):
		hclHeredoc(c)
	default:
		c.advance()
	}
}

func hclString(c *cursor) {
	c.advance()
	for !c.eof() {
		switch {
		case c.peek(0) == '\\':
			c.advanceN(2)
		case c.peek(0) == '"':
			c.advance()
			return
		case c.peek(0) == '\n':
			return
		case c.at("${") || c.at("%{"):
			c.advanceN(2)
			hclInterpolation(c)
		default:
			c.advance()
		}
	}
}

func hclInterpolation(c *cursor) {
	depth := 1
	for !c.eof() {
		switch c.peek(0) {
		case '"':
			hclString(c)
		case '{':
			depth++
			c.advance()
		case '}':
			c.advance()
			if depth--; depth == 0 {
				return
			}
		default:
			c.advance()
		}
	}
}

func hclHeredoc(c *cursor) {
	m := hclHeredocStart.FindStringSubmatch(c.restOfLine())
	if m == nil {
		c.advanceN(2)
		return
	}
	c.skipLine()
	for !c.eof() {
		line := c.restOfLine()
		c.skipLine()
		if strings.TrimSpace(line) == m[2] {
			return
		}
	}
}
