package main

import "testing"

func TestTrimLines(t *testing.T) {
	in := []string{"  a  ", "b", "   ", "c  "}
	got := trimLines(in, false, false, "", false, false, false)
	want := []string{"a", "b", "", "c"}
	if len(got) != len(want) {
		t.Fatalf("长度不符: %#v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("结果不符: %#v", got)
		}
	}
}

func TestTrimFullWidthSpace(t *testing.T) {
	// 全角空格也算空白，应该被去掉
	got := trimLines([]string{"　a　"}, false, false, "", false, false, false)
	if got[0] != "a" {
		t.Fatalf("全角空格没去掉: %q", got[0])
	}
}

func TestTrimLinesBlank(t *testing.T) {
	in := []string{"  a  ", "   ", "c"}
	got := trimLines(in, false, false, "", true, false, false)
	want := []string{"a", "c"}
	if len(got) != len(want) {
		t.Fatalf("去空行长度不符: %#v", got)
	}
}

func TestTrimLeftRight(t *testing.T) {
	if got := trimLines([]string{"  a  "}, true, false, "", false, false, false); got[0] != "a  " {
		t.Fatalf("只去左侧不符: %q", got[0])
	}
	if got := trimLines([]string{"  a  "}, false, true, "", false, false, false); got[0] != "  a" {
		t.Fatalf("只去右侧不符: %q", got[0])
	}
}

func TestTrimChars(t *testing.T) {
	got := trimLines([]string{",.hello.,."}, false, false, ",. ", false, false, false)
	if got[0] != "hello" {
		t.Fatalf("指定字符集裁剪不符: %q", got[0])
	}
}

func TestKeepChars(t *testing.T) {
	// -keep 只保留数字，其余删掉
	got := trimLines([]string{"ab12cd34"}, false, false, "0123456789", false, false, true)
	if got[0] != "1234" {
		t.Fatalf("keep 模式不符: %q", got[0])
	}
	// 不指定 chars 时保留非空白字符
	got = trimLines([]string{"a b\tc"}, false, false, "", false, false, true)
	if got[0] != "abc" {
		t.Fatalf("keep 默认应去掉空白: %q", got[0])
	}
}

func TestMergeBlank(t *testing.T) {
	in := []string{"a", "", "", "", "b"}
	got := trimLines(in, false, false, "", false, true, false)
	want := []string{"a", "", "b"}
	if len(got) != len(want) {
		t.Fatalf("合并空行不符: %#v", got)
	}
}
