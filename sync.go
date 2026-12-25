package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

const (
	beginMarker = "# BEGIN siloignore-manager (managed; edit outside this block)"
	endMarker   = "# END siloignore-manager"
	ignoreFile  = ".siloignore"
)

// RootResult summarizes the outcome for a single library root.
type RootResult struct {
	Root     string
	Patterns []string
	Changed  bool
	DryRun   bool
	Err      error
}

type folderMatch struct {
	depth int
	name  string
}

// SyncAll scans each configured root and updates its managed .siloignore block.
func SyncAll(cfg Config) []RootResult {
	results := make([]RootResult, 0, len(cfg.LibraryRoots))
	for _, root := range cfg.LibraryRoots {
		results = append(results, syncRoot(root, cfg))
	}
	return results
}

func syncRoot(root string, cfg Config) RootResult {
	res := RootResult{
		Root:   root,
		DryRun: cfg.DryRun,
	}

	info, err := os.Stat(root)
	if err != nil {
		res.Err = fmt.Errorf("stat root %q: %w", root, err)
		return res
	}
	if !info.IsDir() {
		res.Err = fmt.Errorf("root %q is not a directory", root)
		return res
	}

	matches, err := findIgnoredFolders(root, cfg.IgnoreFolderNames, cfg.MaxDepth)
	if err != nil {
		res.Err = fmt.Errorf("scan root %q: %w", root, err)
		return res
	}

	patterns := buildPatterns(matches, cfg.IncludeCaseVariants)
	res.Patterns = patterns

	target := filepath.Join(root, ignoreFile)
	existingBytes, err := os.ReadFile(target)
	if err != nil && !os.IsNotExist(err) {
		res.Err = fmt.Errorf("read %q: %w", target, err)
		return res
	}
	existing := string(existingBytes)
	updated := mergeManagedBlock(existing, patterns)

	if updated == existing {
		return res
	}
	res.Changed = true

	if cfg.DryRun {
		return res
	}

	if err := atomicWriteFile(target, []byte(updated), 0o644); err != nil {
		res.Err = fmt.Errorf("write %q: %w", target, err)
		return res
	}
	return res
}

func findIgnoredFolders(root string, targetNames []string, maxDepth int) ([]folderMatch, error) {
	want := make(map[string]struct{}, len(targetNames))
	for _, name := range targetNames {
		want[strings.ToLower(name)] = struct{}{}
	}

	seen := make(map[folderMatch]struct{})
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			// Skip unreadable subdirectories rather than aborting the whole root.
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if path == root || !d.IsDir() {
			return nil
		}
		// Never descend into symlinks.
		if d.Type()&os.ModeSymlink != 0 {
			return filepath.SkipDir
		}

		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		depth := strings.Count(filepath.ToSlash(rel), "/") + 1
		if depth > maxDepth {
			return filepath.SkipDir
		}

		name := d.Name()
		if _, ok := want[strings.ToLower(name)]; ok {
			seen[folderMatch{depth: depth, name: name}] = struct{}{}
			return filepath.SkipDir
		}

		if depth == maxDepth {
			return filepath.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	out := make([]folderMatch, 0, len(seen))
	for m := range seen {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].depth != out[j].depth {
			return out[i].depth < out[j].depth
		}
		return out[i].name < out[j].name
	})
	return out, nil
}

func buildPatterns(matches []folderMatch, includeCaseVariants bool) []string {
	seen := make(map[string]struct{})
	var out []string
	add := func(p string) {
		if _, ok := seen[p]; ok {
			return
		}
		seen[p] = struct{}{}
		out = append(out, p)
	}

	for _, m := range matches {
		prefix := strings.Repeat("*/", m.depth)
		names := []string{m.name}
		if includeCaseVariants {
			names = append(names, strings.ToLower(m.name), titleFirst(m.name))
		}
		for _, n := range names {
			add(prefix + n)
			add(prefix + n + "/*")
		}
	}
	sort.Strings(out)
	return out
}

func titleFirst(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(strings.ToLower(s))
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func mergeManagedBlock(existing string, patterns []string) string {
	var block string
	if len(patterns) > 0 {
		var b strings.Builder
		b.WriteString(beginMarker)
		b.WriteByte('\n')
		for _, p := range patterns {
			b.WriteString(p)
			b.WriteByte('\n')
		}
		b.WriteString(endMarker)
		b.WriteByte('\n')
		block = b.String()
	}

	startIdx := strings.Index(existing, beginMarker)
	endIdx := strings.Index(existing, endMarker)
	if startIdx >= 0 && endIdx > startIdx {
		afterEnd := endIdx + len(endMarker)
		if afterEnd < len(existing) && existing[afterEnd] == '\n' {
			afterEnd++
		}
		prefix := existing[:startIdx]
		suffix := existing[afterEnd:]
		return prefix + block + suffix
	}

	if block == "" {
		return existing
	}
	if existing == "" {
		return block
	}
	if !strings.HasSuffix(existing, "\n") {
		existing += "\n"
	}
	return existing + "\n" + block
}

func atomicWriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".siloignore-manager-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	cleanup = false
	return nil
}
