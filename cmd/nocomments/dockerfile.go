package main

import (
	"regexp"
	"strings"
)

var (
	dockerParserDirective = regexp.MustCompile(`^#\s*(syntax|check|escape)\s*=`)
	dockerHeredoc         = regexp.MustCompile(`<<(-?)["']?([A-Za-z_][A-Za-z0-9_]*)["']?`)
)

type dockerLexer struct {
	src            []byte
	shellSrc       []byte
	lines          []physicalLine
	out            []comment
	directivesOpen bool
}

func scanDockerfile(src []byte) []comment {
	d := &dockerLexer{src: src, shellSrc: append([]byte(nil), src...), lines: splitLines(src), directivesOpen: true}
	for i := 0; i < len(d.lines); {
		i = d.statement(i)
	}
	return d.out
}

func (d *dockerLexer) statement(i int) int {
	t := d.lines[i].trimmed(d.src)
	switch {
	case t == "":
		d.directivesOpen = false
		return i + 1
	case strings.HasPrefix(t, "#"):
		d.commentLine(i, d.directivesOpen && dockerParserDirective.MatchString(t))
		return i + 1
	}
	d.directivesOpen = false
	j, delims := d.instruction(i)
	return d.skipHeredocs(j+1, delims)
}

func (d *dockerLexer) commentLine(i int, directive bool) {
	l := d.lines[i]
	d.out = append(d.out, comment{line: l.number, text: l.trimmed(d.src), standalone: true, directive: directive})
	for k := l.start; k < l.end; k++ {
		d.shellSrc[k] = ' '
	}
}

func (d *dockerLexer) instruction(i int) (int, []heredoc) {
	var delims []heredoc
	j := i
	for {
		if strings.HasPrefix(d.lines[j].trimmed(d.src), "#") {
			d.commentLine(j, false)
		} else {
			delims = append(delims, heredocsIn(d.lines[j].text(d.src))...)
		}
		if j+1 >= len(d.lines) || !d.continues(j) {
			break
		}
		j++
	}
	d.runShell(i, j)
	return j, delims
}

func (d *dockerLexer) continues(j int) bool {
	return strings.HasPrefix(d.lines[j].trimmed(d.src), "#") || d.lines[j].continues(d.src)
}

func (d *dockerLexer) runShell(i, j int) {
	t := d.lines[i].trimmed(d.src)
	word := firstWord(t)
	if !strings.EqualFold(word, "RUN") || strings.HasPrefix(strings.TrimSpace(t[len(word):]), "[") {
		return
	}
	c := newCursor(d.shellSrc)
	start := d.lines[i].start + strings.Index(d.lines[i].text(d.src), word) + len(word)
	d.out = append(d.out, scanShellSpan(&c, start, d.lines[j].end, d.lines[i].number)...)
}

func heredocsIn(line string) []heredoc {
	var out []heredoc
	for _, m := range dockerHeredoc.FindAllStringSubmatch(line, -1) {
		out = append(out, heredoc{delim: m[2], stripTabs: m[1] == "-"})
	}
	return out
}

func (d *dockerLexer) skipHeredocs(i int, delims []heredoc) int {
	for _, h := range delims {
		for i < len(d.lines) {
			done := heredocEnds(d.lines[i].text(d.src), h)
			i++
			if done {
				break
			}
		}
	}
	return i
}
