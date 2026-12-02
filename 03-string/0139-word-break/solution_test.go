package p0139

import "testing"

func TestWordBreak(t *testing.T) {
	t.Skip("实现 WordBreak 后去掉本行，再运行 go test")

	cases := []struct {
		s    string
		dict []string
		want bool
	}{
		{"leetcode", []string{"leet", "code"}, true},
		{"applepenapple", []string{"apple", "pen"}, true},
		{"catsandog", []string{"cats", "dog", "sand", "and", "cat"}, false},
	}
	for _, c := range cases {
		if got := WordBreak(c.s, c.dict); got != c.want {
			t.Errorf("WordBreak(%q, %v) = %v, want %v", c.s, c.dict, got, c.want)
		}
	}
}
