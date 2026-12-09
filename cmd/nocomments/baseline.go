package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

type baseline struct {
	Comments map[string]map[string]int `json:"comments"`
}

type violation struct {
	file string
	line int
	text string
}

func (v violation) key() string { return commentHash(v.text) }

func commentHash(text string) string {
	sum := sha256.Sum256([]byte(normalise(text)))
	return hex.EncodeToString(sum[:8])
}

func normalise(text string) string { return strings.Join(strings.Fields(text), " ") }

func baselineFrom(vs []violation) baseline {
	b := baseline{Comments: map[string]map[string]int{}}
	for _, v := range vs {
		if b.Comments[v.file] == nil {
			b.Comments[v.file] = map[string]int{}
		}
		b.Comments[v.file][v.key()]++
	}
	return b
}

func loadBaseline(root *os.Root, path string) (baseline, error) {
	data, err := root.ReadFile(path)
	if err != nil {
		return baseline{}, err
	}
	var b baseline
	if err := json.Unmarshal(data, &b); err != nil {
		return baseline{}, fmt.Errorf("%s: %w", path, err)
	}
	return b, nil
}

func (b baseline) write(root *os.Root, path string) error {
	if b.Comments == nil {
		b.Comments = map[string]map[string]int{}
	}
	data, err := json.MarshalIndent(b, "", "  ")
	if err != nil {
		return err
	}
	return root.WriteFile(path, append(data, '\n'), 0o600)
}

type staleEntry struct {
	file, hash      string
	baselined, seen int
}

func (b baseline) compare(vs []violation) ([]violation, []staleEntry) {
	seen := map[string]map[string]int{}
	var fresh []violation
	for _, v := range vs {
		if seen[v.file] == nil {
			seen[v.file] = map[string]int{}
		}
		seen[v.file][v.key()]++
		if seen[v.file][v.key()] > b.Comments[v.file][v.key()] {
			fresh = append(fresh, v)
		}
	}
	return fresh, b.staleAgainst(seen)
}

func (b baseline) staleAgainst(seen map[string]map[string]int) []staleEntry {
	var stale []staleEntry
	for file, hashes := range b.Comments {
		for hash, n := range hashes {
			if got := seen[file][hash]; got < n {
				stale = append(stale, staleEntry{file: file, hash: hash, baselined: n, seen: got})
			}
		}
	}
	sort.Slice(stale, func(i, j int) bool {
		if stale[i].file != stale[j].file {
			return stale[i].file < stale[j].file
		}
		return stale[i].hash < stale[j].hash
	})
	return stale
}
