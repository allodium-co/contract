package main

import (
	"regexp"
	"strings"
)

var shellcheckDirective = regexp.MustCompile(`^# ?shellcheck( +[a-z-]+=[^ =#]+)+$`)

type heredoc struct {
	delim     string
	stripTabs bool
}

type shellLexer struct {
	cursor
	pending               []heredoc
	heredocDelimsIndented bool
}

func scanShell(src []byte) []comment {
	l := &shellLexer{cursor: newCursor(src)}
	l.shebang()
	l.run(false)
	return l.out
}

func scanShellSpan(c *cursor, start, end, line int) []comment {
	l := &shellLexer{cursor: c.span(start, end, line)}
	l.run(false)
	return l.out
}

func scanIndentedShellSpan(c *cursor, start, end, line int) []comment {
	l := &shellLexer{cursor: c.span(start, end, line), heredocDelimsIndented: true}
	l.run(false)
	return l.out
}

func shellAllowed(c comment, _ *comment) bool {
	return c.directive || shellcheckDirective.MatchString(c.text)
}

func (l *shellLexer) run(nested bool) {
	wordStart, depth := true, 0
	for !l.eof() {
		ch := l.peek(0)
		switch {
		case ch == '\n':
			l.advance()
			l.readHeredocs()
			wordStart = true
		case ch == '#' && wordStart:
			l.lineComment()
		case ch == ')' && nested && depth == 0:
			l.advance()
			return
		case ch == '(':
			depth++
			l.advance()
			wordStart = true
		case ch == ')':
			depth--
			l.advance()
			wordStart = true
		case ch == '<':
			l.redirect()
			wordStart = true
		case isShellSeparator(ch):
			l.advance()
			wordStart = true
		default:
			l.word(ch)
			wordStart = false
		}
	}
}

func isShellSeparator(ch byte) bool {
	switch ch {
	case ' ', '\t', '\r', ';', '|', '&', '>':
		return true
	}
	return false
}

func (l *shellLexer) word(ch byte) {
	switch ch {
	case '\\':
		l.advanceN(2)
	case '\'':
		l.singleQuoted()
	case '"':
		l.doubleQuoted()
	case '`':
		l.backticks()
	case '$':
		l.dollar()
	default:
		l.advance()
	}
}

func (l *shellLexer) singleQuoted() {
	l.advance()
	for !l.eof() && l.peek(0) != '\'' {
		l.advance()
	}
	l.advance()
}

func (l *shellLexer) doubleQuoted() {
	l.advance()
	for !l.eof() {
		switch l.peek(0) {
		case '\\':
			l.advanceN(2)
		case '"':
			l.advance()
			return
		case '$':
			l.dollar()
		case '`':
			l.backticks()
		default:
			l.advance()
		}
	}
}

func (l *shellLexer) backticks() {
	l.advance()
	for !l.eof() {
		switch l.peek(0) {
		case '\\':
			l.advanceN(2)
		case '`':
			l.advance()
			return
		default:
			l.advance()
		}
	}
}

func (l *shellLexer) dollar() {
	switch l.peek(1) {
	case '(':
		l.advanceN(2)
		l.run(true)
	case '{':
		l.advanceN(2)
		l.parameter()
	case '\'':
		l.advance()
		l.quoted('\'', false)
	default:
		l.advanceN(2)
	}
}

func (l *shellLexer) parameter() {
	depth := 1
	for !l.eof() {
		switch l.peek(0) {
		case '\\':
			l.advanceN(2)
		case '"':
			l.doubleQuoted()
		case '$':
			l.dollar()
		case '{':
			depth++
			l.advance()
		case '}':
			l.advance()
			if depth--; depth == 0 {
				return
			}
		default:
			l.advance()
		}
	}
}

func (l *shellLexer) redirect() {
	if l.at("<<<") {
		l.advanceN(3)
		return
	}
	if !l.at("<<") {
		l.advance()
		return
	}
	l.advanceN(2)
	h := heredoc{stripTabs: l.peek(0) == '-'}
	if h.stripTabs {
		l.advance()
	}
	for isSpace(l.peek(0)) {
		l.advance()
	}
	h.delim = l.heredocDelimiter()
	if h.delim != "" {
		l.pending = append(l.pending, h)
	}
}

func (l *shellLexer) heredocDelimiter() string {
	var delim []byte
	for !l.eof() {
		ch := l.peek(0)
		switch {
		case ch == '\'' || ch == '"':
			l.advance()
			for !l.eof() && l.peek(0) != ch {
				delim = append(delim, l.peek(0))
				l.advance()
			}
			l.advance()
		case ch == '\\':
			delim = append(delim, l.peek(1))
			l.advanceN(2)
		case isSpaceOrEOL(ch) || isShellSeparator(ch) || ch == '<' || ch == '(' || ch == ')':
			return string(delim)
		default:
			delim = append(delim, ch)
			l.advance()
		}
	}
	return string(delim)
}

func (l *shellLexer) readHeredocs() {
	for _, h := range l.pending {
		for !l.eof() {
			line := l.restOfLine()
			l.skipLine()
			if l.heredocDelimsIndented {
				line = strings.TrimLeft(line, " \t")
			}
			if heredocEnds(line, h) {
				break
			}
		}
	}
	l.pending = nil
}

func heredocEnds(line string, h heredoc) bool {
	if h.stripTabs {
		for len(line) > 0 && line[0] == '\t' {
			line = line[1:]
		}
	}
	return line == h.delim || line == h.delim+"\r"
}
