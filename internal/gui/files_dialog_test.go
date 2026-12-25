package gui

import (
	"testing"

	"github.com/omarSemgey/The-Loader/internal/downloadmanager"
)

func TestBuildFileTree(t *testing.T) {
	files := []downloadmanager.TorrentFile{
		{Index: 0, Path: "README.md", Size: 10, Selected: true},
		{Index: 1, Path: "docs/install.md", Size: 20, Selected: true},
		{Index: 2, Path: "docs/usage.md", Size: 30, Selected: false},
		{Index: 3, Path: "assets/logo.png", Size: 40, Selected: true},
	}

	root := buildFileTree("Ubuntu", files)

	if root.name != "Ubuntu" {
		t.Errorf("expected root name %q, got %q", "Ubuntu", root.name)
	}

	if !root.isDir {
		t.Error("expected root to be a directory")
	}

	if root.size != 100 {
		t.Errorf("expected root size 100, got %d", root.size)
	}

	if len(root.children) != 3 {
		t.Fatalf("expected 3 root children, got %d", len(root.children))
	}

	readme := root.children[0]
	if readme.name != "README.md" || readme.isDir {
		t.Errorf("unexpected first child: %+v", readme)
	}

	docs := root.children[1]

	if docs.name != "docs" || !docs.isDir {
		t.Errorf("expected docs directory, got %+v", docs)
	}

	if docs.size != 50 {
		t.Errorf("expected docs size 50, got %d", docs.size)
	}

	if len(docs.children) != 2 {
		t.Fatalf("expected 2 docs children, got %d", len(docs.children))
	}

	if docs.children[0].name != "install.md" {
		t.Errorf("unexpected first docs file: %q", docs.children[0].name)
	}

	if docs.children[1].name != "usage.md" {
		t.Errorf("unexpected second docs file: %q", docs.children[1].name)
	}

	if docs.children[0].index != 1 {
		t.Errorf("expected file index 1, got %d", docs.children[0].index)
	}

	if docs.children[1].index != 2 {
		t.Errorf("expected file index 2, got %d", docs.children[1].index)
	}

	assets := root.children[2]

	if assets.name != "assets" || assets.size != 40 {
		t.Errorf("unexpected assets directory: %+v", assets)
	}
}

func TestBuildFileTreeSingleFile(t *testing.T) {
	files := []downloadmanager.TorrentFile{
		{
			Index:    0,
			Path:     "archive.iso",
			Size:     1024,
			Selected: true,
		},
	}

	root := buildFileTree("archive.iso", files)

	if root.name != "archive.iso" {
		t.Errorf("expected root name archive.iso, got %q", root.name)
	}

	if root.size != 1024 {
		t.Errorf("expected root size 1024, got %d", root.size)
	}

	if len(root.children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(root.children))
	}

	file := root.children[0]

	if file.name != "archive.iso" {
		t.Errorf("expected file name archive.iso, got %q", file.name)
	}

	if file.isDir {
		t.Error("expected child to be a file")
	}

	if file.index != 0 {
		t.Errorf("expected index 0, got %d", file.index)
	}
}

func TestDirectoryReusesExistingDirectory(t *testing.T) {
	root := &fileNode{isDir: true}

	first := root.directory("docs")
	second := root.directory("docs")

	if first != second {
		t.Error("expected directory to be reused")
	}

	if len(root.children) != 1 {
		t.Errorf("expected 1 directory, got %d", len(root.children))
	}
}

func TestSumSizes(t *testing.T) {
	root := &fileNode{
		isDir: true,
		children: []*fileNode{
			{name: "first.txt", size: 100},
			{
				name:  "docs",
				isDir: true,
				children: []*fileNode{
					{name: "one.md", size: 200},
					{name: "two.md", size: 300},
				},
			},
		},
	}

	got := root.sumSizes()

	if got != 600 {
		t.Errorf("expected total size 600, got %d", got)
	}

	if root.size != 600 {
		t.Errorf("expected root size 600, got %d", root.size)
	}

	if root.children[1].size != 500 {
		t.Errorf("expected docs size 500, got %d", root.children[1].size)
	}
}
