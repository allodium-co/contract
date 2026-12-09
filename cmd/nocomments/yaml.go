package main

import "regexp"

var (
	yamlLanguageServer = regexp.MustCompile(`^#\s*yaml-language-server:`)
	yamlShellRunKey    = regexp.MustCompile(`^\s*(-\s+)?run:\s*[|>]`)
)

type blockScalar struct {
	parentIndent int
	indent       int
	shell        bool
	contentStart int
	contentEnd   int
	contentLine  int
}

type yamlLexer struct {
	cursor
	valueStart bool
	lineIndent int
	flowDepth  int
	block      *blockScalar
}

func scanYAML(src []byte) []comment {
	l := &yamlLexer{cursor: newCursor(src)}
	l.startLine()
	for !l.eof() {
		l.step()
	}
	return l.out
}

func yamlAllowed(c comment, _ *comment) bool {
	return c.directive || yamlLanguageServer.MatchString(c.text)
}

func (l *yamlLexer) step() {
	ch := l.peek(0)
	switch {
	case ch == '\n':
		l.advance()
		l.startLine()
	case l.at("{{"):
		l.templateAction(true)
		l.valueStart = false
	case ch == '#' && isSpaceOrEOL(l.prev()):
		l.lineComment()
	case isSpace(ch):
		l.advance()
	case l.valueStart:
		l.valueToken(ch)
	default:
		l.structural(ch)
	}
}

func (l *yamlLexer) valueToken(ch byte) {
	switch {
	case ch == '"' || ch == '\'':
		l.quotedScalar(ch)
		l.valueStart = false
	case ch == '|' || ch == '>':
		l.blockHeader()
	case (ch == '-' || ch == '?') && isSpaceOrEOL(l.peek(1)):
		l.advance()
	case ch == '&' || ch == '!' || ch == '*':
		for !l.eof() && !isSpaceOrEOL(l.peek(0)) {
			l.advance()
		}
	case ch == '[' || ch == '{':
		l.flowDepth++
		l.advance()
	default:
		l.structural(ch)
	}
}

func (l *yamlLexer) structural(ch byte) {
	l.advance()
	switch {
	case ch == ':' && isSpaceOrEOL(l.peek(0)):
		l.valueStart = true
	case ch == ',' && l.flowDepth > 0:
		l.valueStart = true
	case (ch == ']' || ch == '}') && l.flowDepth > 0:
		l.flowDepth--
		l.valueStart = false
	default:
		l.valueStart = false
	}
}

func (l *yamlLexer) quotedScalar(q byte) {
	l.advance()
	for !l.eof() {
		switch {
		case l.at("{{"):
			l.templateAction(true)
		case q == '"' && l.peek(0) == '\\':
			l.advanceN(2)
		case q == '\'' && l.at("''"):
			l.advanceN(2)
		case l.peek(0) == q:
			l.advance()
			return
		default:
			l.advance()
		}
	}
}

func (l *yamlLexer) blockHeader() {
	l.advance()
	for ch := l.peek(0); ch == '+' || ch == '-' || isDigit(ch); ch = l.peek(0) {
		l.advance()
	}
	for isSpace(l.peek(0)) {
		l.advance()
	}
	if l.peek(0) == '#' {
		l.lineComment()
	}
	header := l.currentLine()
	l.toEOL()
	l.block = &blockScalar{
		parentIndent: l.lineIndent,
		indent:       -1,
		shell:        yamlShellRunKey.MatchString(header),
		contentStart: l.pos + 1,
		contentLine:  l.line + 1,
	}
}

func (l *yamlLexer) currentLine() string {
	start := l.pos
	for start > 0 && l.src[start-1] != '\n' {
		start--
	}
	return string(l.src[start:l.pos]) + l.restOfLine()
}

func (l *yamlLexer) endBlock() {
	b := l.block
	l.block = nil
	if b == nil || !b.shell || b.contentEnd <= b.contentStart {
		return
	}
	l.out = append(l.out, scanIndentedShellSpan(&l.cursor, b.contentStart, b.contentEnd, b.contentLine)...)
}

func (l *yamlLexer) startLine() {
	for l.block != nil && !l.eof() {
		indent, blank := l.measureLine()
		if !l.insideBlock(indent, blank) {
			break
		}
		l.toEOL()
		if !blank {
			l.block.contentEnd = l.pos
		}
		l.advance()
	}
	l.endBlock()
	l.lineIndent, _ = l.measureLine()
	l.valueStart = true
}

func (l *yamlLexer) insideBlock(indent int, blank bool) bool {
	if blank {
		return true
	}
	if l.block.indent < 0 && indent > l.block.parentIndent {
		l.block.indent = indent
	}
	return l.block.indent >= 0 && indent >= l.block.indent
}

func (l *yamlLexer) measureLine() (int, bool) {
	i := l.pos
	for i < l.end && l.src[i] == ' ' {
		i++
	}
	for j := i; j < l.end && l.src[j] != '\n'; j++ {
		if !isSpace(l.src[j]) {
			return i - l.pos, false
		}
	}
	return i - l.pos, true
}
