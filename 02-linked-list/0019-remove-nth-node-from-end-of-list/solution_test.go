package p0019

import (
	"reflect"
	"testing"
)

func fromSlice(vals []int) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for _, v := range vals {
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	return dummy.Next
}

func toSlice(head *ListNode) []int {
	var out []int
	for head != nil {
		out = append(out, head.Val)
		head = head.Next
	}
	if out == nil {
		return []int{}
	}
	return out
}

func TestRemoveNthFromEnd(t *testing.T) {
	cases := []struct {
		vals []int
		n    int
		want []int
	}{
		{[]int{1, 2, 3, 4, 5}, 2, []int{1, 2, 3, 5}},
		{[]int{1}, 1, []int{}},
		{[]int{1, 2}, 1, []int{1}},
	}
	for _, c := range cases {
		got := toSlice(RemoveNthFromEnd(fromSlice(c.vals), c.n))
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("vals=%v n=%d got %v, want %v", c.vals, c.n, got, c.want)
		}
	}
}
