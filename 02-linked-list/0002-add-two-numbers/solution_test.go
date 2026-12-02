package p0002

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

func TestAddTwoNumbers(t *testing.T) {
	got := toSlice(AddTwoNumbers(fromSlice([]int{2, 4, 3}), fromSlice([]int{5, 6, 4})))
	want := []int{7, 0, 8}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestAddTwoNumbersCarry(t *testing.T) {
	t.Skip("实现 AddTwoNumbers 后去掉本行，再运行 go test")

	got := toSlice(AddTwoNumbers(fromSlice([]int{9, 9, 9}), fromSlice([]int{1})))
	want := []int{0, 0, 0, 1}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
