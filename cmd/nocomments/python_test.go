package main

import "testing"

func TestPython(t *testing.T) {
	runLexCases(t, python, []lexCase{
		{
			name: "a shebang and tool directives are allowed",
			src: lines(
				"#!/usr/bin/env python3",
				"import os  # noqa: F401",
				"x = []  # type: list[int]",
			),
		},
		{
			name: "comments are violations",
			src: lines(
				"# explains",
				"y = 1  # trailing",
			),
			want: []string{"1: # explains", "2: # trailing"},
		},
		{
			name: "hashes in strings are not comments",
			src: lines(
				`a = "#" + '# x'`,
				`b = r"\" # still the string"`,
				`c = """`,
				"# docstring line",
				`"""`,
				"d = '''# also''' # real",
			),
			want: []string{"6: # real"},
		},
		{
			name: "a URL is not a comment",
			src:  lines(`u = "https://example.com/#frag"`),
		},
	})
}
