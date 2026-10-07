package baseline

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var ErrSourceLocationUnavailable = errors.New("baseline: build source location unavailable (built with -trimpath?)")

func SourceDir() (string, error) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		return "", ErrSourceLocationUnavailable
	}
	return filepath.Dir(file), nil
}

func ModuleRoot() (string, error) {
	dir, err := SourceDir()
	if err != nil {
		return "", err
	}
	start := dir
	for {
		_, err = os.Stat(filepath.Join(dir, "go.mod"))
		if err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("baseline: go.mod not found above %s", start)
		}
		dir = parent
	}
}

func AddAllow(domains []string) error {
	return mutate(func(doc *baselineDoc) {
		doc.Allowlist = dedupSorted(append(doc.Allowlist, domains...))
	})
}

func AddBlock(domains []string) error {
	return mutate(func(doc *baselineDoc) {
		doc.Blocklist = dedupSorted(append(doc.Blocklist, domains...))
	})
}

func RemoveAllow(domains []string) error {
	return mutate(func(doc *baselineDoc) {
		doc.Allowlist = removeAll(doc.Allowlist, domains)
	})
}

func RemoveBlock(domains []string) error {
	return mutate(func(doc *baselineDoc) {
		doc.Blocklist = removeAll(doc.Blocklist, domains)
	})
}

func baselinePath() (string, error) {
	dir, err := SourceDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "baseline.yaml"), nil
}

func mutate(fn func(*baselineDoc)) error {
	path, err := baselinePath()
	if err != nil {
		return err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}

	var doc baselineDoc
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return fmt.Errorf("parsing %s: %w", path, err)
	}

	fn(&doc)

	out, err := yaml.Marshal(doc)
	if err != nil {
		return fmt.Errorf("encoding %s: %w", path, err)
	}

	return os.WriteFile(path, out, 0o644)
}

func dedupSorted(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, it := range items {
		it = strings.ToLower(strings.TrimSpace(it))
		if it == "" || seen[it] {
			continue
		}
		seen[it] = true
		out = append(out, it)
	}
	sort.Strings(out)
	return out
}

func removeAll(list, remove []string) []string {
	drop := make(map[string]bool, len(remove))
	for _, d := range remove {
		drop[strings.ToLower(strings.TrimSpace(d))] = true
	}

	out := make([]string, 0, len(list))
	for _, item := range list {
		if !drop[strings.ToLower(item)] {
			out = append(out, item)
		}
	}
	return out
}
