package main

import "testing"

func TestJS(t *testing.T) {
	runLexCases(t, javascript, []lexCase{
		{
			name: "eslint and typescript directives and a shebang are allowed",
			src: lines(
				"#!/usr/bin/env node",
				"/* eslint-disable no-console */",
				"// eslint-disable-next-line no-undef",
				"/* global htmx */",
				"// @ts-check",
				`/// <reference types="node" />`,
				"run();",
			),
		},
		{
			name: "line block and doc comments are violations",
			src: lines(
				"// explains",
				"const a = 1; // trailing",
				"/** jsdoc */",
				"/* block",
				"   continues */",
			),
			want: []string{"1: // explains", "2: // trailing", "3: /** jsdoc */", "4: /* block continues */"},
		},
		{
			name: "comment markers inside strings and template literals are not comments",
			src: lines(
				`const a = "// x", b = '/* y */';`,
				"const c = "+bt+"${a} // z"+bt+";",
				"const d = "+bt+"${ "+bt+"/* nested */"+bt+" }"+bt+";",
				"const e = "+bt+"line one",
				"// line two of the template",
				bt+";",
			),
		},
		{
			name: "a URL in a string is not a comment",
			src:  lines(`fetch("https://example.com/a//b");`),
		},
		{
			name: "regular expression literals hide slashes",
			src: lines(
				`const r = /\/\/+/g; // real`,
				"x.replace(/^#/, '');",
				"const s = /[/]/.test(y);",
				"const q = a / b / c; // division",
				"return /\\/*/.exec(z);",
			),
			want: []string{"1: // real", "4: // division"},
		},
	})
}

func TestCSS(t *testing.T) {
	runLexCases(t, css, []lexCase{
		{
			name: "block comments are violations",
			src: lines(
				"/* palette */",
				".a { color: red; } /* trailing */",
			),
			want: []string{"1: /* palette */", "2: /* trailing */"},
		},
		{
			name: "comment markers in strings and URLs are not comments",
			src: lines(
				`.a::before { content: "/* not */"; }`,
				".b { background: url(https://example.com/x.png); }",
				`.c { background: url("//cdn.example.com/y.png"); }`,
			),
		},
	})
}
