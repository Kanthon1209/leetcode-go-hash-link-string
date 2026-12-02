package p0072

import "testing"

func TestMinDistance(t *testing.T) {
	t.Skip("实现 MinDistance 后去掉本行，再运行 go test")

	cases := []struct {
		a, b string
		want int
	}{
		{"horse", "ros", 3},
		{"intention", "execution", 5},
		{"", "a", 1},
	}
	for _, c := range cases {
		if got := MinDistance(c.a, c.b); got != c.want {
			t.Errorf("MinDistance(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
