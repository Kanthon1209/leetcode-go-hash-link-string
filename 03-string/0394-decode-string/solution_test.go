package p0394

import "testing"

func TestDecodeString(t *testing.T) {
	t.Skip("实现 DecodeString 后去掉本行，再运行 go test")

	cases := []struct {
		s, want string
	}{
		{"3[a]2[bc]", "aaabcbc"},
		{"3[a2[c]]", "accaccacc"},
		{"2[abc]3[cd]ef", "abcabccdcdcdef"},
	}
	for _, c := range cases {
		if got := DecodeString(c.s); got != c.want {
			t.Errorf("DecodeString(%q) = %q, want %q", c.s, got, c.want)
		}
	}
}
