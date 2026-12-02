package p0438

import (
	"reflect"
	"sort"
	"testing"
)

func TestFindAnagrams(t *testing.T) {
	t.Skip("实现 FindAnagrams 后去掉本行，再运行 go test")

	cases := []struct {
		s, p string
		want []int
	}{
		{"cbaebabacd", "abc", []int{0, 6}},
		{"abab", "ab", []int{0, 1, 2}},
	}
	for _, c := range cases {
		got := FindAnagrams(c.s, c.p)
		sort.Ints(got)
		want := append([]int(nil), c.want...)
		sort.Ints(want)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("FindAnagrams(%q, %q) = %v, want %v", c.s, c.p, got, want)
		}
	}
}
