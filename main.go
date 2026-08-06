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
func trimLines(lines []string, left, right bool, chars string, blank, mergeBlank bool) []string {
	cut := func(s string) string {
		if chars != "" {
			if left && !right {
				return strings.TrimLeft(s, chars)
			}
			if right && !left {
				return strings.TrimRight(s, chars)
			}
			return strings.Trim(s, chars)
		}
		if left && !right {
			return strings.TrimLeft(s, " \t")
		}
		if right && !left {
			return strings.TrimRight(s, " \t")
		}
		return strings.TrimSpace(s)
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
	flag.Parse()

	var lines []string
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	for _, l := range trimLines(lines, *left, *right, *chars, *blank, *mergeBlank) {
		fmt.Println(l)
	}
}
