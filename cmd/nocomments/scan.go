package main

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os/exec"
	"path/filepath"
	"strings"
)

type languageStats struct {
	files, comments, directives, violations int
}

type report struct {
	violations []violation
	stats      map[string]*languageStats
}

func gitFiles(root string) ([]string, error) {
	cmd := exec.CommandContext(context.Background(), "git", "ls-files", "-z")
	cmd.Dir = root
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, errors.New("git ls-files: " + strings.TrimSpace(stderr.String()) + ": " + err.Error())
	}
	var files []string
	for _, f := range strings.Split(string(out), "\x00") {
		if f != "" {
			files = append(files, filepath.ToSlash(f))
		}
	}
	return files, nil
}

func scanFiles(fsys fs.FS, files []string) (report, error) {
	r := report{stats: map[string]*languageStats{}}
	for _, name := range files {
		src, ok, err := readRegular(fsys, name)
		if err != nil {
			return r, err
		}
		if ok {
			r.scanFile(name, src)
		}
	}
	return r, nil
}

func readRegular(fsys fs.FS, name string) ([]byte, bool, error) {
	info, err := fs.Lstat(fsys, name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return nil, false, err
	}
	src, err := fs.ReadFile(fsys, name)
	return src, err == nil, err
}

func (r *report) scanFile(name string, src []byte) {
	lang, ok := classify(name, src)
	if !ok || generatedFile(lang, src) {
		return
	}
	comments := lang.scan(src)
	bad := judge(lang, comments)
	st := r.stats[lang.name]
	if st == nil {
		st = &languageStats{}
		r.stats[lang.name] = st
	}
	st.files++
	st.comments += len(comments)
	st.violations += len(bad)
	st.directives += len(comments) - len(bad)
	for _, c := range bad {
		r.violations = append(r.violations, violation{file: name, line: c.line, text: c.text})
	}
}

func judge(lang language, comments []comment) []comment {
	var bad []comment
	for i, c := range comments {
		var next *comment
		if i+1 < len(comments) {
			next = &comments[i+1]
		}
		if !lang.allowed(c, next) {
			bad = append(bad, c)
		}
	}
	return bad
}
