# md5sum

`md5sum` 在 Windows 上得另外装。这个用标准库 `crypto/md5` 复刻，用法几乎一样：

```bash
md5sum file1 file2
md5sum -c checksum.txt   # 按 "hex  path" 每行校验
```

`-c` 模式兼容 GNU 格式（带 `*` 前缀的文件名也能认），逐文件复核，有一个不对就列出文件名并以非零退出。

## License

MIT
