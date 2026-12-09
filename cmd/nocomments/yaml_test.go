package main

import "testing"

func TestYAML(t *testing.T) {
	runLexCases(t, yaml, []lexCase{
		{
			name: "a language server directive and helm template comments are allowed",
			src: lines(
				"# yaml-language-server: $schema=https://json.schemastore.org/chart.json",
				`{{/* the chart's name */}}`,
				"{{- /*",
				"  spans lines",
				"*/ -}}",
				"name: x",
			),
		},
		{
			name: "whole line and trailing comments are violations",
			src: lines(
				"# top",
				"key: value # trailing",
				"list:",
				"  - a # item",
				"  # indented",
			),
			want: []string{"1: # top", "2: # trailing", "4: # item", "5: # indented"},
		},
		{
			name: "hash inside quoted and plain scalars is not a comment",
			src: lines(
				`a: "x # y"`,
				`b: 'it''s # z'`,
				"c: a#b",
				"d: [ '#', \"#\", e#f ]",
				"e: don't # real",
			),
			want: []string{"5: # real"},
		},
		{
			name: "a URL with a fragment is not a comment",
			src:  lines("url: https://example.com/a#frag"),
		},
		{
			name: "multi line quoted scalars hide hashes",
			src: lines(
				`a: "first`,
				"  # still the string",
				`  last"`,
				"b: 'one",
				"  # also the string'",
				"c: 1 # real",
			),
			want: []string{"6: # real"},
		},
		{
			name: "block scalar content is data",
			src: lines(
				"script: |",
				"  # content",
				"",
				"  more",
				"folded: >- # header comment",
				"  # content",
				"after: 1 # real",
			),
			want: []string{"5: # header comment", "7: # real"},
		},
		{
			name: "a run block is shell and its comments count",
			src: lines(
				"steps:",
				"  - run: |",
				"      # shell comment",
				`      echo "# not" # trailing`,
				"      cat <<EOF",
				"      # heredoc data",
				"      EOF",
				"      # after heredoc",
				"  - name: next",
			),
			want: []string{"3: # shell comment", "4: # trailing", "8: # after heredoc"},
		},
		{
			name: "template actions with quotes do not open scalars",
			src: lines(
				`v: {{ .Values.x | default "#" }} # real`,
				`w: "{{ printf "%s#" .x }}"`,
				"x: ${{ format('#{0}', github.ref) }}",
				"{{- if .Values.enabled }}",
				"y: 1",
				"{{- end }}",
			),
			want: []string{"1: # real"},
		},
	})
}
