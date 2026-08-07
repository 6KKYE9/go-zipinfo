package main

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

func TestListZip(t *testing.T) {
	// 临时造一个 zip 再读回来，验证能正确列条目
	dir := t.TempDir()
	zp := filepath.Join(dir, "t.zip")
	f, _ := os.Create(zp)
	w := zip.NewWriter(f)
	w.Create("a.txt")
	w.Create("b.txt")
	w.Close()
	f.Close()

	lines, err := listZip(zp)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("期望 2 个条目，实际 %d", len(lines))
	}
}
