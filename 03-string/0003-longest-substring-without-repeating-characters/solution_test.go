package p0003

import "testing"

func TestLengthOfLongestSubstring(t *testing.T) {
	t.Skip("实现 LengthOfLongestSubstring 后去掉本行，再运行 go test")

	cases := []struct {
		s    string
		want int
	}{
		{"abcabcbb", 3},
		{"bbbbb", 1},
		{"pwwkew", 3},
		{"", 0},
	}
	for _, c := range cases {
		if got := LengthOfLongestSubstring(c.s); got != c.want {
			t.Errorf("LengthOfLongestSubstring(%q) = %d, want %d", c.s, got, c.want)
		}
	}
}
