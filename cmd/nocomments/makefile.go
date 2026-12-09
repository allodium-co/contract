package main

import (
	"regexp"
	"strconv"
	"strings"
)

var makeHelpRange = regexp.MustCompile(`sed -n ['"]?(\d+),(\d+)p['"]?\s+(\$\(MAKEFILE_LIST\)|\$\((first|last)word \$\(MAKEFILE_LIST\)\)|Makefile)`)

func scanMakefile(src []byte) []comment {
	c := newCursor(src)
	lines := splitLines(src)
	inDefine := false
	for i := 0; i < len(lines); i++ {
		word := firstWord(lines[i].trimmed(src))
		if inDefine {
			inDefine = word != "endef"
			continue
		}
		j := logicalEnd(src, lines, i)
		if strings.HasPrefix(lines[i].text(src), "\t") {
			c.out = append(c.out, scanShellSpan(&c, lines[i].start+1, lines[j].end, lines[i].number)...)
		} else {
			inDefine = word == "define"
			c.out = append(c.out, makeComment(&c, lines[i], lines[j].end)...)
		}
		i = j
	}
	markHelpRange(src, c.out)
	return c.out
}

func makeComment(c *cursor, first physicalLine, end int) []comment {
	sc := c.span(first.start, end, first.number)
	depth := 0
	for !sc.eof() {
		ch := sc.peek(0)
		switch {
		case ch == '\\':
			sc.advanceN(2)
		case ch == '$' && (sc.peek(1) == '(' || sc.peek(1) == '{'):
			depth++
			sc.advanceN(2)
		case (ch == ')' || ch == '}') && depth > 0:
			depth--
			sc.advance()
		case ch == '#' && depth == 0:
			start, line := sc.pos, sc.line
			sc.pos = sc.end
			sc.emit(start, line)
			return sc.out
		default:
			sc.advance()
		}
	}
	return nil
}

func markHelpRange(src []byte, comments []comment) {
	m := makeHelpRange.FindSubmatch(src)
	if m == nil {
		return
	}
	from, _ := strconv.Atoi(string(m[1]))
	to, _ := strconv.Atoi(string(m[2]))
	for i := range comments {
		if comments[i].line >= from && comments[i].line <= to {
			comments[i].directive = true
		}
	}
}

func firstWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return ""
}

func directiveOnly(c comment, _ *comment) bool { return c.directive }
