package main

import "regexp"

var (
	jsToolDirective = regexp.MustCompile(`^(//\s*eslint-|/\*\s*eslint(-[a-z-]+)?\s|/\*\s*globals?\s|//\s*@ts-|///\s*<reference\s)`)
	jsExprKeywords  = map[string]bool{
		"return": true, "typeof": true, "instanceof": true, "in": true, "of": true, "new": true,
		"delete": true, "void": true, "throw": true, "case": true, "do": true, "else": true,
		"yield": true, "await": true,
	}
)

type jsLexer struct {
	cursor
	regexOK bool
}

func scanJS(src []byte) []comment {
	l := &jsLexer{cursor: newCursor(src)}
	l.shebang()
	l.run(false)
	return l.out
}

func scanJSSpan(c *cursor, start, end, line int) []comment {
	l := &jsLexer{cursor: c.span(start, end, line)}
	l.run(false)
	return l.out
}

func jsAllowed(c comment, _ *comment) bool {
	return c.directive || jsToolDirective.MatchString(c.text)
}

func (l *jsLexer) run(untilBrace bool) {
	depth := 0
	l.regexOK = true
	for !l.eof() {
		ch := l.peek(0)
		switch {
		case l.at("//"):
			l.lineComment()
		case l.at("/*"):
			l.blockComment("/*", "*/")
		case ch == '}' && untilBrace && depth == 0:
			l.advance()
			return
		case ch == '{' || ch == '}':
			depth += braceDelta(ch)
			l.advance()
			l.regexOK = true
		default:
			l.token(ch)
		}
	}
}

func braceDelta(ch byte) int {
	if ch == '{' {
		return 1
	}
	return -1
}

func (l *jsLexer) token(ch byte) {
	switch {
	case ch == '/':
		l.slash()
	case ch == '"' || ch == '\'':
		l.quoted(ch, true)
		l.regexOK = false
	case ch == '`':
		l.templateLiteral()
		l.regexOK = false
	case isIdentByte(ch) || ch == '$':
		l.regexOK = jsExprKeywords[l.identifier()]
	case ch == ')' || ch == ']':
		l.advance()
		l.regexOK = false
	case isSpaceOrEOL(ch):
		l.advance()
	default:
		l.advance()
		l.regexOK = true
	}
}

func (l *jsLexer) identifier() string {
	start := l.pos
	for !l.eof() && (isIdentByte(l.peek(0)) || l.peek(0) == '$') {
		l.advance()
	}
	return string(l.src[start:l.pos])
}

func (l *jsLexer) slash() {
	if l.regexOK && l.regexLiteral() {
		l.regexOK = false
		return
	}
	l.advance()
	l.regexOK = true
}

func (l *jsLexer) regexLiteral() bool {
	i, inClass := l.pos+1, false
	for i < l.end && l.src[i] != '\n' {
		switch ch := l.src[i]; {
		case ch == '\\':
			i++
		case ch == '[':
			inClass = true
		case ch == ']':
			inClass = false
		case ch == '/' && !inClass:
			l.pos = i + 1
			for !l.eof() && isIdentByte(l.peek(0)) {
				l.advance()
			}
			return true
		}
		i++
	}
	return false
}

func (l *jsLexer) templateLiteral() {
	l.advance()
	for !l.eof() {
		switch {
		case l.peek(0) == '\\':
			l.advanceN(2)
		case l.peek(0) == '`':
			l.advance()
			return
		case l.at("${"):
			l.advanceN(2)
			l.run(true)
		default:
			l.advance()
		}
	}
}

func scanCSS(src []byte) []comment {
	c := newCursor(src)
	return scanCSSSpan(&c, 0, len(src), 1)
}

func scanCSSSpan(c *cursor, start, end, line int) []comment {
	sc := c.span(start, end, line)
	for !sc.eof() {
		switch ch := sc.peek(0); {
		case sc.at("/*"):
			sc.blockComment("/*", "*/")
		case ch == '"' || ch == '\'':
			sc.quoted(ch, true)
		default:
			sc.advance()
		}
	}
	return sc.out
}
