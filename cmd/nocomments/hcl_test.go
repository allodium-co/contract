package main

import "testing"

func TestTerraform(t *testing.T) {
	runLexCases(t, hcl, []lexCase{
		{
			name: "tool directives are allowed",
			src: lines(
				"# tflint-ignore: terraform_unused_declarations",
				`variable "x" {}`,
			),
		},
		{
			name: "hash slash and block comments are violations",
			src: lines(
				"# explains",
				`a = 1 // trailing`,
				"/* block */",
			),
			want: []string{"1: # explains", "2: // trailing", "3: /* block */"},
		},
		{
			name: "comment markers in strings and interpolations are not comments",
			src: lines(
				`a = "x # y // z"`,
				`b = "${var.x}#y"`,
				`c = "${format("%s#", "a")} // still a string"`,
			),
		},
		{
			name: "a URL is not a comment",
			src:  lines(`u = "https://example.com/a//b#frag"`),
		},
		{
			name: "heredoc bodies are data",
			src: lines(
				"policy = <<EOF",
				"# data",
				"EOF",
				"script = <<-EOT",
				"  // data",
				"  EOT",
				"# real",
			),
			want: []string{"7: # real"},
		},
	})
}
