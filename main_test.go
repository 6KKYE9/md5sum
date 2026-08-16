package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSumFile(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "x.txt")
	// "abc" 的 md5 是 900150983cd24fb0d6963f7d28e17f72
	if err := os.WriteFile(f, []byte("abc"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := sumFile(f)
	if err != nil {
		t.Fatal(err)
	}
	if got != "900150983cd24fb0d6963f7d28e17f72" {
		t.Fatalf("md5 不对: %s", got)
	}
}

func TestVerify(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "x.txt")
	os.WriteFile(f, []byte("hello"), 0o644)
	sum, _ := sumFile(f)

	chk := filepath.Join(dir, "checksum.txt")
	os.WriteFile(chk, []byte(sum+"  x.txt\n"), 0o644)
	if err := verify(chk); err != nil {
		t.Fatalf("该通过却报错: %v", err)
	}

	// 改坏一个
	os.WriteFile(chk, []byte("deadbeefdeadbeefdeadbeefdeadbeef  x.txt\n"), 0o644)
	if err := verify(chk); err == nil {
		t.Fatal("错的校验文件应该报错")
	}
}
