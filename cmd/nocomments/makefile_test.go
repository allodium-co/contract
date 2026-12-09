package main

import "testing"

func TestMakefile(t *testing.T) {
	runLexCases(t, makefile, []lexCase{
		{
			name: "the help header that make help prints is allowed and the rest is not",
			src: lines(
				"# =====",
				"# Project",
				"#   make test   run tests",
				"# =====",
				"",
				"help:",
				"\t@sed -n '2,3p' $(MAKEFILE_LIST) | sed 's/^# //'",
			),
			want: []string{"1: # =====", "4: # ====="},
		},
		{
			name: "whole line and trailing comments are violations",
			src: lines(
				"# explains",
				"VAR := x # trailing",
				"all:",
				"\techo hi # recipe trailing",
				"\t# recipe comment",
			),
			want: []string{"1: # explains", "2: # trailing", "4: # recipe trailing", "5: # recipe comment"},
		},
		{
			name: "escaped and quoted hashes are not comments",
			src: lines(
				`A := a\#b`,
				"B := $(shell printf '#')",
				"all:",
				"\techo \"# not\" '# nor' $$#",
			),
		},
		{
			name: "a URL is not a comment",
			src:  lines("URL := https://example.com/a//b"),
		},
		{
			name: "define bodies are data",
			src: lines(
				"define SCRIPT",
				"# data",
				"endef",
				"# real",
			),
			want: []string{"4: # real"},
		},
		{
			name: "a recipe continuation stays one shell command",
			src: lines(
				"all:",
				"\techo \"a \\",
				"\t# inside the string\"",
			),
		},
	})
}
