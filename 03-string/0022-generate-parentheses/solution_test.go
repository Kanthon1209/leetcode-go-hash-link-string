package p0022

import (
	"reflect"
	"sort"
	"testing"
)

func TestGenerateParenthesis(t *testing.T) {
	t.Skip("实现 GenerateParenthesis 后去掉本行，再运行 go test")

	got := GenerateParenthesis(3)
	sort.Strings(got)
	want := []string{"((()))", "(()())", "(())()", "()(())", "()()()"}
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	got = GenerateParenthesis(1)
	if !reflect.DeepEqual(got, []string{"()"}) && !reflect.DeepEqual(sorted(got), []string{"()"}) {
		t.Errorf("n=1 got %v, want [()]", got)
	}
}

func sorted(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}
