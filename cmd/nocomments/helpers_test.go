package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

const bt = "`"

type lexCase struct {
	name string
	src  string
	want []string
}

func lines(ls ...string) string { return strings.Join(ls, "\n") + "\n" }

func violationsOf(lang language, src string) []string {
	got := []string{}
	for _, c := range judge(lang, lang.scan([]byte(src))) {
		got = append(got, fmt.Sprintf("%d: %s", c.line, oneLine(c.text)))
	}
	return got
}

func runLexCases(t *testing.T, lang language, cases []lexCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			want := tc.want
			if want == nil {
				want = []string{}
			}
			if got := violationsOf(lang, tc.src); !slices.Equal(got, want) {
				t.Errorf("violations\n got: %q\nwant: %q\nsource:\n%s", got, want, tc.src)
			}
		})
	}
}
