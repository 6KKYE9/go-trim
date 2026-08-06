package main

import "testing"

func TestTrimLines(t *testing.T) {
	in := []string{"  a  ", "b", "   ", "c  "}
	got := trimLines(in, false, false, "", false, false)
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

func TestTrimLinesBlank(t *testing.T) {
	in := []string{"  a  ", "   ", "c"}
	got := trimLines(in, false, false, "", true, false)
	want := []string{"a", "c"}
	if len(got) != len(want) {
		t.Fatalf("去空行长度不符: %#v", got)
	}
}

func TestTrimLeftRight(t *testing.T) {
	if got := trimLines([]string{"  a  "}, true, false, "", false, false); got[0] != "a  " {
		t.Fatalf("只去左侧不符: %q", got[0])
	}
	if got := trimLines([]string{"  a  "}, false, true, "", false, false); got[0] != "  a" {
		t.Fatalf("只去右侧不符: %q", got[0])
	}
}

func TestTrimChars(t *testing.T) {
	got := trimLines([]string{",.hello.,."}, false, false, ",. ", false, false)
	if got[0] != "hello" {
		t.Fatalf("指定字符集裁剪不符: %q", got[0])
	}
}

func TestMergeBlank(t *testing.T) {
	in := []string{"a", "", "", "", "b"}
	got := trimLines(in, false, false, "", false, true)
	want := []string{"a", "", "b"}
	if len(got) != len(want) {
		t.Fatalf("合并空行不符: %#v", got)
	}
}
