package p0142

import "testing"

func fromSliceWithCycle(vals []int, pos int) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	var entry *ListNode
	for i, v := range vals {
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
		if i == pos {
			entry = cur
		}
	}
	if pos >= 0 {
		cur.Next = entry
	}
	return dummy.Next
}

func TestDetectCycleHasCycle(t *testing.T) {

	head := fromSliceWithCycle([]int{3, 2, 0, -4}, 1)
	got := DetectCycle(head)
	if got == nil || got.Val != 2 {
		t.Fatalf("期望环入口值为 2，得到 %#v", got)
	}
}

func TestDetectCycleNoCycle(t *testing.T) {

	head := fromSliceWithCycle([]int{1, 2}, -1)
	if got := DetectCycle(head); got != nil {
		t.Fatalf("期望无环，得到 %#v", got)
	}
}
