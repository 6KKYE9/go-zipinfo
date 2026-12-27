# go-zipinfo

压缩包没解压之前想知道里面装了什么、压完省了多少空间，还得双击打开看。

列出 zip 压缩包内的文件清单：名称、原始大小、压缩后大小。

## 安装

```bash
go build -o go-zipinfo.exe
```

## 用法

```bash
go-zipinfo archive.zip
```

输出示例：

```
a.txt                                   12 ->          8
b.txt                                  120 ->         90
```

## 说明

零依赖纯 Go，直接用标准库 `archive/zip`。
