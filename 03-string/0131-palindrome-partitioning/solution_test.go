package p0131

import (
	"testing"
)

func TestPartition(t *testing.T) {
	t.Skip("实现 Partition 后去掉本行，再运行 go test")

	got := Partition("aab")
	if len(got) != 2 {
		t.Fatalf("aab 通常有 2 种分割，得到 %v", got)
	}

	got = Partition("a")
	if len(got) != 1 || len(got[0]) != 1 || got[0][0] != "a" {
		t.Fatalf("a 应得到 [[a]]，得到 %v", got)
	}
}
