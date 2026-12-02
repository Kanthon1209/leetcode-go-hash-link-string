package p0763

import (
	"reflect"
	"testing"
)

func TestPartitionLabels(t *testing.T) {
	t.Skip("实现 PartitionLabels 后去掉本行，再运行 go test")

	cases := []struct {
		s    string
		want []int
	}{
		{"ababcbacadefegdehijhklij", []int{9, 7, 8}},
		{"eccbbbbdec", []int{10}},
	}
	for _, c := range cases {
		if got := PartitionLabels(c.s); !reflect.DeepEqual(got, c.want) {
			t.Errorf("PartitionLabels(%q) = %v, want %v", c.s, got, c.want)
		}
	}
}
