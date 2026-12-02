package p0017

import (
	"reflect"
	"sort"
	"testing"
)

func TestLetterCombinations(t *testing.T) {
	t.Skip("实现 LetterCombinations 后去掉本行，再运行 go test")

	got := LetterCombinations("23")
	sort.Strings(got)
	want := []string{"ad", "ae", "af", "bd", "be", "bf", "cd", "ce", "cf"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	if got := LetterCombinations(""); len(got) != 0 {
		t.Errorf("空输入应得到空列表，got %v", got)
	}
}
