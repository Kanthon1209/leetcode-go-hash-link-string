package p0438

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

var benchmarkResult []int

func TestFindAnagrams(t *testing.T) {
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

func BenchmarkFindAnagrams(b *testing.B) {
	s := strings.Repeat("cbaebabacd", 1000)
	p := "abc"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		benchmarkResult = FindAnagrams(s, p)
	}
}
