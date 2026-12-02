package p0347

import (
	"testing"
)

func TestTopKFrequent(t *testing.T) {

	got := TopKFrequent([]int{1, 1, 1, 2, 2, 3}, 2)
	if len(got) != 2 {
		t.Fatalf("期望 2 个元素，得到 %v", got)
	}
	seen := map[int]bool{}
	for _, v := range got {
		seen[v] = true
	}
	if !seen[1] || !seen[2] {
		t.Errorf("期望包含 1 和 2，得到 %v", got)
	}
}
