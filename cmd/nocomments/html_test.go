package main

import "testing"

func TestHTML(t *testing.T) {
	runLexCases(t, html, []lexCase{
		{
			name: "html and go template comments are violations",
			src: lines(
				"<!-- page header -->",
				`{{/* explains the block */}}`,
				`{{- /* trimmed */ -}}`,
				"<p>hi</p>",
			),
			want: []string{"1: <!-- page header -->", "2: {{/* explains the block */}}", "3: {{- /* trimmed */ -}}"},
		},
		{
			name: "comment markers in attributes and actions are not comments",
			src: lines(
				`<div title="<!-- not -->" data-x='/* nor */'></div>`,
				`<a href="{{ url "a/*b" }}">x</a>`,
				`{{ printf "<!-- %s -->" .X }}`,
			),
		},
		{
			name: "a URL is not a comment",
			src:  lines(`<a href="https://example.com/a//b#frag">x</a>`),
		},
		{
			name: "script and style bodies are scanned as js and css",
			src: lines(
				"<script>",
				`  const u = "https://example.com"; // inline`,
				"</script>",
				"<style>",
				"  .a { color: red; } /* style */",
				"</style>",
			),
			want: []string{"2: // inline", "5: /* style */"},
		},
	})
}
