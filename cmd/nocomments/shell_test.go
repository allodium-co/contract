package main

import "testing"

func TestShell(t *testing.T) {
	runLexCases(t, shell, []lexCase{
		{
			name: "a shebang on line one and bare shellcheck directives are allowed",
			src: lines(
				"#!/usr/bin/env bash",
				"# shellcheck disable=SC2034",
				"# shellcheck source=lib.sh shell=bash",
				"x=1",
			),
		},
		{
			name: "a shellcheck directive carrying prose is a violation",
			src: lines(
				"# shellcheck disable=SC2064 # expand now",
				"trap \"rm -rf $d\" EXIT",
			),
			want: []string{"1: # shellcheck disable=SC2064 # expand now"},
		},
		{
			name: "a shebang below line one is a comment",
			src:  lines("echo hi", "#!/bin/sh"),
			want: []string{"2: #!/bin/sh"},
		},
		{
			name: "whole line and trailing comments are violations",
			src: lines(
				"# explains the script",
				"echo a # trailing",
				"f() { # in a body",
				"  :",
				"}",
			),
			want: []string{"1: # explains the script", "2: # trailing", "3: # in a body"},
		},
		{
			name: "hash inside quotes and words is not a comment",
			src: lines(
				`echo "a # b" 'c # d' $'e # f' a#b`,
				`x="$(printf '%s' "#")" # real`,
				"y="+bt+"echo '#'"+bt,
			),
			want: []string{"2: # real"},
		},
		{
			name: "parameter expansions that use hash are not comments",
			src: lines(
				`echo ${#arr[@]} $# ${x#pre} ${x##*/} "${f#"${root}/"}" $((16#ff))`,
			),
		},
		{
			name: "a URL with a fragment is not a comment",
			src:  lines("curl -fsS https://example.com/a#frag"),
		},
		{
			name: "heredoc bodies are data",
			src: lines(
				"cat <<EOF",
				"# written to the file",
				"EOF",
				"cat <<-'END' >out",
				"\t# also data",
				"\tEND",
				`cat <<"Q"`,
				"# quoted delimiter",
				"Q",
				"# after the heredocs",
			),
			want: []string{"10: # after the heredocs"},
		},
		{
			name: "a here string is not a heredoc",
			src: lines(
				`grep x <<< "# data"`,
				"# comment",
			),
			want: []string{"2: # comment"},
		},
		{
			name: "comments inside command substitution count",
			src: lines(
				"x=$(",
				"  # inside",
				"  echo 1",
				")",
			),
			want: []string{"2: # inside"},
		},
	})
}
