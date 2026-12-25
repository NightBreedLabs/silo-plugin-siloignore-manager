package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	publicmanifest "github.com/Silo-Server/silo-plugin-sdk/pkg/pluginsdk/manifest"
)

func TestManifestValidAndSubscriptionsClean(t *testing.T) {
	m, err := publicmanifest.Load(manifestJSON)
	if err != nil {
		t.Fatalf("manifest.Load failed: %v", err)
	}
	if problems := publicmanifest.SubscriptionProblems(m); len(problems) > 0 {
		t.Fatalf("unexpected subscription problems: %v", problems)
	}
}

func TestSyncRootGeneratesDepthAwarePatternsAndPreservesUserLines(t *testing.T) {
	root := t.TempDir()
	mustMkdirAll(t, filepath.Join(root, "Show A", "backdrops"))
	mustMkdirAll(t, filepath.Join(root, "Show A", "Season 01", "Backdrops"))
	mustMkdirAll(t, filepath.Join(root, "Movie B", "extrathumbs"))
	// Deeper than max_depth=2 should be ignored
	mustMkdirAll(t, filepath.Join(root, "Show C", "Season 01", "Disc 1", "backdrops"))

	existing := "# User custom rule\n*.sample.mkv\n"
	if err := os.WriteFile(filepath.Join(root, ".siloignore"), []byte(existing), 0o644); err != nil {
		t.Fatalf("seed .siloignore: %v", err)
	}

	cfg := Config{
		LibraryRoots:        []string{root},
		IgnoreFolderNames:   []string{"backdrops", "extrathumbs"},
		MaxDepth:            2,
		IncludeCaseVariants: true,
		DryRun:              false,
	}

	res := syncRoot(root, cfg)
	if res.Err != nil {
		t.Fatalf("syncRoot error: %v", res.Err)
	}
	if !res.Changed {
		t.Fatalf("expected file to be updated")
	}

	gotBytes, err := os.ReadFile(filepath.Join(root, ".siloignore"))
	if err != nil {
		t.Fatalf("read .siloignore: %v", err)
	}
	got := string(gotBytes)

	for _, want := range []string{
		"# User custom rule",
		"*.sample.mkv",
		beginMarker,
		"*/backdrops",
		"*/Backdrops",
		"*/backdrops/*",
		"*/Backdrops/*",
		"*/*/backdrops",
		"*/*/Backdrops",
		"*/*/backdrops/*",
		"*/*/Backdrops/*",
		"*/extrathumbs",
		"*/Extrathumbs",
		endMarker,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("expected %q in .siloignore, got:\n%s", want, got)
		}
	}
	if strings.Contains(got, "*/*/*/backdrops") {
		t.Errorf("did not expect depth-3 pattern with max_depth=2, got:\n%s", got)
	}

	// Second run should be idempotent.
	res2 := syncRoot(root, cfg)
	if res2.Err != nil {
		t.Fatalf("second syncRoot error: %v", res2.Err)
	}
	if res2.Changed {
		t.Fatalf("expected second syncRoot to report no change")
	}
}

func TestSyncRootDryRunDoesNotWrite(t *testing.T) {
	root := t.TempDir()
	mustMkdirAll(t, filepath.Join(root, "Movie A", "backdrops"))

	cfg := Config{
		LibraryRoots:        []string{root},
		IgnoreFolderNames:   []string{"backdrops"},
		MaxDepth:            2,
		IncludeCaseVariants: true,
		DryRun:              true,
	}

	res := syncRoot(root, cfg)
	if res.Err != nil {
		t.Fatalf("syncRoot error: %v", res.Err)
	}
	if !res.Changed || !res.DryRun {
		t.Fatalf("expected Changed=true and DryRun=true, got %+v", res)
	}
	if _, err := os.Stat(filepath.Join(root, ".siloignore")); !os.IsNotExist(err) {
		t.Fatalf("expected .siloignore not to be created in dry_run mode")
	}
}

func mustMkdirAll(t *testing.T, p string) {
	t.Helper()
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatalf("mkdir %q: %v", p, err)
	}
}
