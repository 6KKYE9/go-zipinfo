# go-zipinfo

想临时起个服务、查个 IP、探个端口，还要装一堆东西？没必要。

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
