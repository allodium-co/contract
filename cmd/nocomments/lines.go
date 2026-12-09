package main

import "strings"

type physicalLine struct {
	start, end, number int
}

func (p physicalLine) text(src []byte) string { return string(src[p.start:p.end]) }

func (p physicalLine) trimmed(src []byte) string {
	return strings.TrimSpace(p.text(src))
}

func (p physicalLine) continues(src []byte) bool {
	t := strings.TrimRight(p.text(src), " \t\r")
	n := len(t) - len(strings.TrimRight(t, "\\"))
	return n%2 == 1
}

func splitLines(src []byte) []physicalLine {
	var out []physicalLine
	start := 0
	for i, ch := range src {
		if ch == '\n' {
			out = append(out, physicalLine{start: start, end: i, number: len(out) + 1})
			start = i + 1
		}
	}
	if start < len(src) {
		out = append(out, physicalLine{start: start, end: len(src), number: len(out) + 1})
	}
	return out
}

func logicalEnd(src []byte, lines []physicalLine, i int) int {
	for i+1 < len(lines) && lines[i].continues(src) {
		i++
	}
	return i
}
