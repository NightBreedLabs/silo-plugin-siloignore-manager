package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	pluginv1 "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginproto/silo/plugin/v1"
)

const (
	defaultIgnoreFolders = "backdrops,extrathumbs,extrafanart,theme-videos,trickplay"
	defaultMaxDepth      = 3
	minMaxDepth          = 1
	maxAllowedDepth      = 6
)

// Config holds the plugin settings supplied via Runtime.Configure.
type Config struct {
	LibraryRoots        []string
	IgnoreFolderNames   []string
	MaxDepth            int
	IncludeCaseVariants bool
	DryRun              bool
}

func defaultConfig() Config {
	return Config{
		IgnoreFolderNames:   splitList(defaultIgnoreFolders),
		MaxDepth:            defaultMaxDepth,
		IncludeCaseVariants: true,
		DryRun:              true,
	}
}

func parseConfig(entries []*pluginv1.ConfigEntry) Config {
	cfg := defaultConfig()
	for _, entry := range entries {
		if entry == nil || entry.GetValue() == nil {
			continue
		}
		m := entry.GetValue().AsMap()
		if len(m) == 0 {
			continue
		}
		// Silo stores each global config entry as a JSON object; support either
		// direct field keys or a single wrapped "value" key.
		applyValue := func(key string, val any) {
			switch key {
			case "library_roots":
				if s, ok := val.(string); ok {
					cfg.LibraryRoots = normalizePaths(splitList(s))
				}
			case "ignore_folder_names":
				if s, ok := val.(string); ok {
					if names := normalizeNames(splitList(s)); len(names) > 0 {
						cfg.IgnoreFolderNames = names
					}
				}
			case "max_depth":
				if n, ok := parseInt(val); ok {
					if n < minMaxDepth {
						n = minMaxDepth
					} else if n > maxAllowedDepth {
						n = maxAllowedDepth
					}
					cfg.MaxDepth = n
				}
			case "include_case_variants":
				if b, ok := parseBool(val); ok {
					cfg.IncludeCaseVariants = b
				}
			case "dry_run":
				if b, ok := parseBool(val); ok {
					cfg.DryRun = b
				}
			}
		}

		if wrapped, ok := m["value"]; ok && len(m) == 1 {
			applyValue(entry.GetKey(), wrapped)
			continue
		}
		for k, v := range m {
			applyValue(k, v)
		}
	}
	return cfg
}

func parseInt(val any) (int, bool) {
	switch v := val.(type) {
	case float64:
		return int(v), true
	case int:
		return v, true
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(v))
		return n, err == nil
	default:
		n, err := strconv.Atoi(strings.TrimSpace(fmt.Sprint(v)))
		return n, err == nil
	}
}

func parseBool(val any) (bool, bool) {
	switch v := val.(type) {
	case bool:
		return v, true
	case string:
		b, err := strconv.ParseBool(strings.TrimSpace(v))
		return b, err == nil
	default:
		return false, false
	}
}

func splitList(raw string) []string {
	parts := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r'
	})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func normalizePaths(paths []string) []string {
	seen := make(map[string]struct{}, len(paths))
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		cleaned := filepath.Clean(p)
		if !filepath.IsAbs(cleaned) {
			continue
		}
		if _, ok := seen[cleaned]; ok {
			continue
		}
		seen[cleaned] = struct{}{}
		out = append(out, cleaned)
	}
	return out
}

func normalizeNames(names []string) []string {
	seen := make(map[string]struct{}, len(names))
	out := make([]string, 0, len(names))
	for _, n := range names {
		n = strings.Trim(n, "/")
		if n == "" || strings.Contains(n, "/") || n == "." || n == ".." {
			continue
		}
		lower := strings.ToLower(n)
		if _, ok := seen[lower]; ok {
			continue
		}
		seen[lower] = struct{}{}
		out = append(out, lower)
	}
	return out
}
