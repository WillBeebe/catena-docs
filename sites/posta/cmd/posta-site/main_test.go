package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestPublication(t *testing.T) {
	root := t.TempDir()
	for _, name := range append(assets(), configFile) {
		b, err := os.ReadFile(filepath.Join("..", "..", "site", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, name), b, 0644); err != nil {
			t.Fatal(err)
		}
	}
	build := func(check, sync bool) error { return runSite(root, check, sync, io.Discard, io.Discard) }
	if err := build(true, false); err != nil {
		t.Fatal(err)
	}
	dist := filepath.Join(root, "dist")
	if _, err := os.Stat(dist); !os.IsNotExist(err) {
		t.Fatal("check wrote dist")
	}
	if err := os.WriteFile(filepath.Join(root, "agents.md"), []byte("one & two < three"), 0644); err != nil {
		t.Fatal(err)
	}
	if build(true, false) == nil {
		t.Fatal("accepted stale brief")
	}
	if err := build(false, true); err != nil {
		t.Fatal(err)
	}
	if err := build(true, false); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dist)
	if err != nil || len(entries) != len(assets()) {
		t.Fatalf("unexpected publication: %v %v", entries, err)
	}
	if err := os.WriteFile(filepath.Join(root, "sitemap.xml"), []byte("<urlset/>"), 0644); err != nil {
		t.Fatal(err)
	}
	if build(true, false) == nil {
		t.Fatal("accepted missing canonical route")
	}
}
