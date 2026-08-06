package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

// 去每行首尾空白；-blank 时再丢掉整行空白的行
func trimLines(lines []string, blank bool) []string {
	var out []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if blank && l == "" {
			continue
		}
		out = append(out, l)
	}
	return out
}

func main() {
	blank := flag.Bool("blank", false, "顺带删掉空行")
	flag.Parse()

	var lines []string
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	for _, l := range trimLines(lines, *blank) {
		fmt.Println(l)
	}
}
