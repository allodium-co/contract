package main

import (
	"bytes"
	"strings"
)

type htmlLexer struct {
	cursor
}

func scanHTML(src []byte) []comment {
	l := &htmlLexer{cursor: newCursor(src)}
	for !l.eof() {
		switch {
		case l.at("<!--"):
			l.blockComment("<!--", "-->")
		case l.at("{{"):
			l.templateAction(false)
		case l.peek(0) == '<' && isLetter(l.peek(1)):
			l.tag()
		default:
			l.advance()
		}
	}
	return l.out
}

func isLetter(ch byte) bool { return ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z') }

func (l *htmlLexer) tag() {
	l.advance()
	start := l.pos
	for !l.eof() && (isLetter(l.peek(0)) || isDigit(l.peek(0)) || l.peek(0) == '-') {
		l.advance()
	}
	name := strings.ToLower(string(l.src[start:l.pos]))
	for !l.eof() && l.peek(0) != '>' {
		l.tagToken()
	}
	l.advance()
	if name == "script" || name == "style" {
		l.rawText(name)
	}
}

func (l *htmlLexer) tagToken() {
	switch ch := l.peek(0); {
	case l.at("{{"):
		l.templateAction(false)
	case ch == '"' || ch == '\'':
		l.attributeValue(ch)
	default:
		l.advance()
	}
}

func (l *htmlLexer) attributeValue(q byte) {
	l.advance()
	for !l.eof() {
		switch {
		case l.at("{{"):
			l.templateAction(false)
		case l.peek(0) == q:
			l.advance()
			return
		default:
			l.advance()
		}
	}
}

func (l *htmlLexer) rawText(name string) {
	rest := bytes.ToLower(l.src[l.pos:l.end])
	end := l.end
	if i := bytes.Index(rest, []byte("</"+name)); i >= 0 {
		end = l.pos + i
	}
	if name == "script" {
		l.out = append(l.out, scanJSSpan(&l.cursor, l.pos, end, l.line)...)
	} else {
		l.out = append(l.out, scanCSSSpan(&l.cursor, l.pos, end, l.line)...)
	}
	for l.pos < end {
		l.advance()
	}
}
