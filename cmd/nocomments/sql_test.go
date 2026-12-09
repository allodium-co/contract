package main

import "testing"

func TestSQL(t *testing.T) {
	runLexCases(t, sql, []lexCase{
		{
			name: "migration tool directives are allowed",
			src: lines(
				"-- +goose Up",
				"CREATE TABLE t (id int);",
			),
		},
		{
			name: "line and nested block comments are violations",
			src: lines(
				"-- explains",
				"SELECT 1; -- trailing",
				"/* outer /* inner */ still outer */",
			),
			want: []string{"1: -- explains", "2: -- trailing", "3: /* outer /* inner */ still outer */"},
		},
		{
			name: "comment markers in strings identifiers and dollar quotes are not comments",
			src: lines(
				"SELECT 'it''s -- not', E'\\' -- nor', \"odd--name\";",
				"CREATE FUNCTION f() RETURNS int AS $$ SELECT 1 -- body $$ LANGUAGE sql;",
				"DO $fn$ /* body */ $fn$;",
				"SELECT $1 -- param",
			),
			want: []string{"4: -- param"},
		},
		{
			name: "a URL is not a comment",
			src:  lines("INSERT INTO links VALUES ('https://example.com/a//b');"),
		},
	})
}
