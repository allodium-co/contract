package main

import "testing"

func TestDockerfile(t *testing.T) {
	runLexCases(t, dockerfile, []lexCase{
		{
			name: "parser directives at the top are allowed",
			src: lines(
				"# syntax=docker/dockerfile:1",
				"# check=skip=JSONArgsRecommended",
				"FROM alpine",
			),
		},
		{
			name: "a parser directive after an instruction is a comment",
			src: lines(
				"FROM alpine",
				"# syntax=docker/dockerfile:1",
			),
			want: []string{"2: # syntax=docker/dockerfile:1"},
		},
		{
			name: "comment lines and shell comments in RUN are violations",
			src: lines(
				"# build stage",
				"FROM golang AS build",
				"RUN go build ./... && \\",
				"  # inside the continuation",
				"  echo done # shell trailing",
			),
			want: []string{"1: # build stage", "4: # inside the continuation", "5: # shell trailing"},
		},
		{
			name: "hashes in quotes and non RUN instructions are not comments",
			src: lines(
				"FROM alpine",
				`RUN echo "# not" '# nor'`,
				`ENV X="a # b"`,
				"LABEL url=https://example.com/#frag",
				`CMD ["sh", "-c", "echo # exec form"]`,
			),
		},
		{
			name: "heredoc bodies are data",
			src: lines(
				"FROM alpine",
				"RUN <<EOF",
				"# script data",
				"echo hi",
				"EOF",
				"COPY <<-CONF /etc/x.conf",
				"\t# config data",
				"\tCONF",
				"# real",
			),
			want: []string{"9: # real"},
		},
	})
}
