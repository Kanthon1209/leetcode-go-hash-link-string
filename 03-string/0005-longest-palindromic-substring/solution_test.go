package p0005

import "testing"

func isPalindrome(s string) bool {
	i, j := 0, len(s)-1
	for i < j {
		if s[i] != s[j] {
			return false
		}
		i++
		j--
	}
	return true
}

func TestLongestPalindrome(t *testing.T) {
	t.Skip("实现 LongestPalindrome 后去掉本行，再运行 go test")

	got := LongestPalindrome("babad")
	if len(got) != 3 || !isPalindrome(got) {
		t.Errorf("babad 的最长回文长度应为 3，得到 %q", got)
	}

	got = LongestPalindrome("cbbd")
	if got != "bb" {
		t.Errorf("cbbd 期望 bb，得到 %q", got)
	}
}
