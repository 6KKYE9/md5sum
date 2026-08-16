package main

import (
	"crypto/md5"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	check := flag.String("c", "", "校验文件模式：读入 hex+path 列表逐个复核")
	flag.Parse()

	if *check != "" {
		if err := verify(*check); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	files := flag.Args()
	if len(files) == 0 {
		fmt.Println("用法: md5sum 文件1 [文件2 ...]  或  md5sum -c 校验文件")
		os.Exit(2)
	}

	var failed bool
	for _, f := range files {
		sum, err := sumFile(f)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", f, err)
			failed = true
			continue
		}
		fmt.Printf("%s  %s\n", sum, f)
	}
	if failed {
		os.Exit(1)
	}
}

// sumFile 算单文件 md5（hex）。
func sumFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := md5.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// verify 读校验文件（"hex  path" 每行一个），逐个复核。
func verify(checkFile string) error {
	data, err := os.ReadFile(checkFile)
	if err != nil {
		return err
	}
	baseDir := filepath.Dir(checkFile)
	var bad []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		want := fields[0]
		name := strings.TrimPrefix(fields[1], "*")
		full := name
		if !filepath.IsAbs(name) {
			full = filepath.Join(baseDir, name)
		}
		got, err := sumFile(full)
		if err != nil || got != want {
			bad = append(bad, name)
		}
	}
	if len(bad) > 0 {
		sort.Strings(bad)
		return fmt.Errorf("校验失败的 %d 个: %s", len(bad), strings.Join(bad, ", "))
	}
	fmt.Println("全部校验通过")
	return nil
}
