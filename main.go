package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

// 去每行首尾的空白或指定字符
// left/right 控制只去哪一侧；chars 非空时按字符集裁剪（而不是空白）
// blank 丢弃空行，mergeBlank 把连续空行压成一行
// keep 为真时反过来：只保留 chars 里的字符，其余删掉
func trimLines(lines []string, left, right bool, chars string, blank, mergeBlank, keep bool) []string {
	cut := func(s string) string {
		if keep {
			// 只保留 chars 里的字符（默认空白之外的文本都留）
			allow := func(r rune) bool {
				if chars == "" {
					return r != ' ' && r != '\t' && r != '\n' && r != '\r'
				}
				return strings.IndexRune(chars, r) >= 0
			}
			var b strings.Builder
			for _, r := range s {
				if allow(r) {
					b.WriteRune(r)
				}
			}
			return b.String()
		}
		if chars != "" {
			if left && !right {
				return strings.TrimLeft(s, chars)
			}
			if right && !left {
				return strings.TrimRight(s, chars)
			}
			return strings.Trim(s, chars)
		}
		// 默认按空白裁剪，全角空格也算
		const ws = " \t　\n\r"
		if left && !right {
			return strings.TrimLeft(s, ws)
		}
		if right && !left {
			return strings.TrimRight(s, ws)
		}
		return strings.Trim(s, ws)
	}
	var out []string
	prevBlank := false
	for _, l := range lines {
		l = cut(l)
		empty := l == ""
		if blank && empty {
			continue
		}
		if mergeBlank && empty && prevBlank {
			continue
		}
		out = append(out, l)
		prevBlank = empty
	}
	return out
}

func main() {
	blank := flag.Bool("blank", false, "顺带删掉空行")
	left := flag.Bool("l", false, "只去掉左侧空白")
	right := flag.Bool("r", false, "只去掉右侧空白")
	chars := flag.String("chars", "", "按指定字符集裁剪，比如 -chars \",. \" ")
	mergeBlank := flag.Bool("merge-blank", false, "把连续的空行压成一行")
	keep := flag.Bool("keep", false, "反过来：只保留 -chars 里的字符，其余删掉（不指定 -chars 时保留非空白字符）")
	outPath := flag.String("o", "", "结果写到这个文件，不给就打到标准输出")
	flag.Parse()

	var lines []string
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	// 超长行会让 Scan 提前返回 false，不检查就等于悄悄截断输入
	if err := sc.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "读取输入失败: %v\n", err)
		os.Exit(1)
	}
	out := trimLines(lines, *left, *right, *chars, *blank, *mergeBlank, *keep)
	if *outPath != "" {
		// 结果为空时别写出一个只有换行的文件，那样下游 wc -l 会数出 1 行
		var body string
		if len(out) > 0 {
			body = strings.Join(out, "\n") + "\n"
		}
		if err := os.WriteFile(*outPath, []byte(body), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "写文件失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("已写出 %s\n", *outPath)
		return
	}
	for _, l := range out {
		fmt.Println(l)
	}
}
