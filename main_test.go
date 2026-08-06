package main

import "testing"

func TestTrimLines(t *testing.T) {
	in := []string{"  a  ", "b", "   ", "c  "}
	got := trimLines(in, false)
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
	got := trimLines(in, true)
	want := []string{"a", "c"}
	if len(got) != len(want) {
		t.Fatalf("去空行长度不符: %#v", got)
	}
}
