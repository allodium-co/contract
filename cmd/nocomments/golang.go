package main

import (
	"go/scanner"
	"go/token"
	"regexp"
	"strings"
)

var (
	goGeneratedMarker = regexp.MustCompile(`^// Code generated .* DO NOT EDIT\.$`)
	goToolDirective   = regexp.MustCompile(`^//go:[a-z]+`)
	nolintGosec       = regexp.MustCompile(`^//nolint:gosec // G\d{3}(/G\d{3})?: [^.;]{1,80}$`)
	nolintOther       = regexp.MustCompile(`^//nolint:[a-z]+ // [^.;]{1,80}$`)
	nolintPointsAway  = regexp.MustCompile(`(?i)\b(see|above|below)\b`)
)

func scanGo(src []byte) []comment {
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(src))
	var s scanner.Scanner
	s.Init(file, src, func(token.Position, string) {}, scanner.ScanComments)
	var out []comment
	codeLine, seenCode := 0, false
	for {
		pos, tok, lit := s.Scan()
		if tok == token.EOF {
			return out
		}
		line := file.Line(pos)
		if tok != token.COMMENT {
			seenCode, codeLine = true, line
			continue
		}
		if !seenCode && goGeneratedMarker.MatchString(lit) {
			return nil
		}
		out = append(out, comment{line: line, text: strings.TrimRight(lit, " \t\r"), standalone: codeLine != line})
	}
}

func goAllowed(c comment, next *comment) bool {
	if goToolDirective.MatchString(c.text) {
		return true
	}
	if !strings.HasPrefix(c.text, "//nolint") {
		return false
	}
	return nolintReasonValid(c.text) && !continuesOnNextLine(c, next)
}

func nolintReasonValid(text string) bool {
	if nolintPointsAway.MatchString(text) {
		return false
	}
	if strings.HasPrefix(text, "//nolint:gosec ") {
		return nolintGosec.MatchString(text)
	}
	return nolintOther.MatchString(text)
}

func continuesOnNextLine(c comment, next *comment) bool {
	return next != nil && next.line == c.line+1 && next.standalone && !strings.HasPrefix(next.text, "//nolint")
}
