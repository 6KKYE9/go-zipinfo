// go-zipinfo 列出 zip 压缩包内的文件清单：名称、大小、压缩后大小。
package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"os"
)

// listZip 返回压缩包里每个条目的名称、原始大小、压缩后大小。
func listZip(path string) ([]string, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	var lines []string
	for _, f := range zr.File {
		lines = append(lines, fmt.Sprintf("%-40s %8d -> %8d",
			f.Name, f.UncompressedSize64, f.CompressedSize64))
	}
	return lines, nil
}

func main() {
	flag.Parse()
	if flag.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "用法: go-zipinfo <文件.zip>")
		os.Exit(1)
	}
	lines, err := listZip(flag.Arg(0))
	if err != nil {
		fmt.Fprintln(os.Stderr, "打开失败:", err)
		os.Exit(1)
	}
	for _, l := range lines {
		fmt.Println(l)
	}
}
