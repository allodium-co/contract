package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	exitClean       = 0
	exitViolations  = 1
	exitUsage       = 2
	defaultBaseline = ".nocomments-baseline.json"
	maxShownRunes   = 200
)

func main() {
	os.Exit(run(os.Args[1:], ".", os.Stdout, os.Stderr))
}

type options struct {
	baseline      string
	writeBaseline bool
	stats         bool
}

func parseFlags(args []string, stderr io.Writer) (options, error) {
	var o options
	fl := flag.NewFlagSet("nocomments", flag.ContinueOnError)
	fl.SetOutput(stderr)
	fl.StringVar(&o.baseline, "baseline", "", "JSON file of accepted violations, relative to the repository root; fail on new ones and on entries that no longer match")
	fl.BoolVar(&o.writeBaseline, "write-baseline", false, "write every current violation to the -baseline file (default "+defaultBaseline+") and exit 0")
	fl.BoolVar(&o.stats, "stats", false, "print comment, directive and violation counts per language to stderr")
	if err := fl.Parse(args); err != nil {
		return o, err
	}
	if fl.NArg() > 0 {
		return o, fmt.Errorf("unexpected arguments: %s", strings.Join(fl.Args(), " "))
	}
	return o, nil
}

func run(args []string, root string, stdout, stderr io.Writer) int {
	o, err := parseFlags(args, stderr)
	if err != nil {
		return exitUsage
	}
	files, err := gitFiles(root)
	if err != nil {
		fmt.Fprintln(stderr, "nocomments:", err)
		return exitUsage
	}
	rep, err := scanFiles(os.DirFS(root), files)
	if err != nil {
		fmt.Fprintln(stderr, "nocomments:", err)
		return exitUsage
	}
	if o.stats {
		printStats(stderr, rep.stats)
	}
	if o.writeBaseline {
		return writeBaseline(o, root, rep, stderr)
	}
	return check(o, root, rep, stdout, stderr)
}

func writeBaseline(o options, root string, rep report, stderr io.Writer) int {
	path := o.baseline
	if path == "" {
		path = defaultBaseline
	}
	err := withRoot(root, func(r *os.Root) error { return baselineFrom(rep.violations).write(r, path) })
	if err != nil {
		fmt.Fprintln(stderr, "nocomments:", err)
		return exitUsage
	}
	fmt.Fprintf(stderr, "nocomments: wrote %d violations to %s\n", len(rep.violations), path)
	return exitClean
}

func withRoot(dir string, f func(*os.Root) error) error {
	r, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer r.Close()
	return f(r)
}

func check(o options, root string, rep report, stdout, stderr io.Writer) int {
	base := baseline{}
	if o.baseline != "" {
		err := withRoot(root, func(r *os.Root) error {
			var err error
			base, err = loadBaseline(r, o.baseline)
			return err
		})
		if err != nil {
			fmt.Fprintln(stderr, "nocomments:", err)
			return exitUsage
		}
	}
	fresh, stale := base.compare(rep.violations)
	for _, v := range fresh {
		fmt.Fprintf(stdout, "%s:%d: %s\n", v.file, v.line, oneLine(v.text))
	}
	for _, s := range stale {
		fmt.Fprintf(stdout, "%s: baseline entry %s no longer matches (baselined %d, found %d); shrink the baseline with -write-baseline\n", s.file, s.hash, s.baselined, s.seen)
	}
	if len(fresh)+len(stale) == 0 {
		return exitClean
	}
	fmt.Fprintf(stderr, "nocomments: %d comments outside the directive allowlist, %d stale baseline entries\n", len(fresh), len(stale))
	return exitViolations
}

func oneLine(text string) string {
	s := normalise(text)
	if utf8.RuneCountInString(s) <= maxShownRunes {
		return s
	}
	return string([]rune(s)[:maxShownRunes]) + "…"
}

func printStats(w io.Writer, stats map[string]*languageStats) {
	names := make([]string, 0, len(stats))
	for n := range stats {
		names = append(names, n)
	}
	sort.Strings(names)
	fmt.Fprintf(w, "%-12s %7s %9s %11s %11s\n", "language", "files", "comments", "directives", "violations")
	var total languageStats
	for _, n := range names {
		s := stats[n]
		fmt.Fprintf(w, "%-12s %7d %9d %11d %11d\n", n, s.files, s.comments, s.directives, s.violations)
		total.files += s.files
		total.comments += s.comments
		total.directives += s.directives
		total.violations += s.violations
	}
	fmt.Fprintf(w, "%-12s %7d %9d %11d %11d\n", "total", total.files, total.comments, total.directives, total.violations)
}
