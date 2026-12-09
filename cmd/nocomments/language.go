package main

import (
	"path"
	"regexp"
	"strings"
)

type language struct {
	name    string
	scan    func(src []byte) []comment
	allowed func(c comment, next *comment) bool
}

var (
	golang     = language{"go", scanGo, goAllowed}
	shell      = language{"shell", scanShell, shellAllowed}
	yaml       = language{"yaml", scanYAML, yamlAllowed}
	makefile   = language{"makefile", scanMakefile, directiveOnly}
	dockerfile = language{"dockerfile", scanDockerfile, directiveOnly}
	javascript = language{"js", scanJS, jsAllowed}
	css        = language{"css", scanCSS, directiveOnly}
	html       = language{"html", scanHTML, directiveOnly}
	hcl        = language{"terraform", scanHCL, hclAllowed}
	python     = language{"python", scanPython, pythonAllowed}
	sql        = language{"sql", scanSQL, sqlAllowed}
)

var (
	byExtension = map[string]language{
		".go": golang,
		".sh": shell, ".bash": shell, ".zsh": shell, ".bats": shell,
		".yaml": yaml, ".yml": yaml, ".tpl": yaml,
		".mk": makefile,
		".js": javascript, ".mjs": javascript, ".cjs": javascript, ".jsx": javascript,
		".ts": javascript, ".mts": javascript, ".cts": javascript, ".tsx": javascript,
		".css":  css,
		".html": html, ".htm": html, ".tmpl": html, ".gohtml": html,
		".tf": hcl, ".tfvars": hcl, ".hcl": hcl,
		".py":  python,
		".sql": sql,
	}
	byBaseName = map[string]language{
		"Makefile": makefile, "makefile": makefile, "GNUmakefile": makefile,
		"Dockerfile": dockerfile, "Containerfile": dockerfile,
	}
	shebangInterpreter = regexp.MustCompile(`^#!\S*?(?:/env(?:\s+-S)?\s+|/)(sh|bash|zsh|dash|ksh|python[0-9.]*|node)\b`)
	generatedMarker    = regexp.MustCompile(`Code generated .* DO NOT EDIT\.`)
)

func classify(name string, src []byte) (language, bool) {
	base := path.Base(name)
	if l, ok := byBaseName[base]; ok {
		return l, true
	}
	if strings.HasPrefix(base, "Dockerfile.") || strings.HasPrefix(base, "Containerfile.") || strings.HasSuffix(base, ".Dockerfile") {
		return dockerfile, true
	}
	if ext := path.Ext(base); ext != "" {
		l, ok := byExtension[strings.ToLower(ext)]
		return l, ok
	}
	return byShebang(src)
}

func byShebang(src []byte) (language, bool) {
	first, _, _ := strings.Cut(string(src[:min(len(src), 200)]), "\n")
	m := shebangInterpreter.FindStringSubmatch(first)
	switch {
	case m == nil:
		return language{}, false
	case strings.HasPrefix(m[1], "python"):
		return python, true
	case m[1] == "node":
		return javascript, true
	}
	return shell, true
}

func generatedFile(lang language, src []byte) bool {
	if lang.name == golang.name {
		return false
	}
	head := src[:min(len(src), 1024)]
	return generatedMarker.Match(head)
}
