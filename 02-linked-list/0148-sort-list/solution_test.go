package p0148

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

func TestSortList(t *testing.T) {
	cases := []struct {
		vals []int
		want []int
	}{
		{[]int{4, 2, 1, 3}, []int{1, 2, 3, 4}},
		{[]int{-1, 5, 3, 4, 0}, []int{-1, 0, 3, 4, 5}},
		{[]int{}, []int{}},
	}
	for _, c := range cases {
		got := toSlice(SortList(fromSlice(c.vals)))
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("vals=%v got %v, want %v", c.vals, got, c.want)
		}
	}
}
