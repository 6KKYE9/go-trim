# go-trim

一堆文本要处理，开编辑器点来点去太慢，命令行一把梭最省事。

﻿去掉每行首尾的空白；加 -blank 顺手把整行空白的空行也删掉。全角空格也算空白。

用法：
  cat 乱糟糟.txt | go-trim
  cat 乱糟糟.txt | go-trim -blank
  cat 乱糟糟.txt | go-trim -l                # 只去左边
  cat 乱糟糟.txt | go-trim -r                # 只去右边
  cat 乱糟糟.txt | go-trim -chars ",. "      # 按指定字符集裁剪
  cat 乱糟糟.txt | go-trim -keep -chars "0-9"   # 反过来，只留数字
  cat 乱糟糟.txt | go-trim -merge-blank      # 连续空行压成一行
  cat 乱糟糟.txt | go-trim -o 干净.txt        # 写到文件

参数：
  -blank       删掉整行空白的空行
  -l / -r      只去左侧 / 右侧空白
  -chars 集    按这个字符集裁剪首尾（而不是空白）
  -keep        反过来：只保留 -chars 里的字符，其余删掉（没给 -chars 时去掉空白）
  -merge-blank 把连续的空行压成一行
  -o 文件      结果写到文件，不给就打到标准输出

测试：
  go test
