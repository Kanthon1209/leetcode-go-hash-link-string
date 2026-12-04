package p1143

import "testing"

func TestLongestCommonSubsequence(t *testing.T) {

	cases := []struct {
		a, b string
		want int
	}{
		{"abcde", "ace", 3},
		{"abc", "abc", 3},
		{"abc", "def", 0},
	}
	for _, c := range cases {
		if got := LongestCommonSubsequence(c.a, c.b); got != c.want {
			t.Errorf("LongestCommonSubsequence(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
