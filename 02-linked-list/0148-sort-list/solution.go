package p0148

import (
	"cmp"
	"slices"
)

type Entry struct {
	Value int
	Node  *ListNode
}

// ListNode 与力扣定义一致。
type ListNode struct {
	Val  int
	Next *ListNode
}

// SortList 按升序排序链表，返回新的头节点。
func SortList(head *ListNode) *ListNode {
	tmp := []*Entry{}
	for cur := head; cur != nil; cur = cur.Next {
		tmp = append(tmp, &Entry{cur.Val, cur})
	}
	slices.SortFunc(tmp, func(a, b *Entry) int {
		return cmp.Compare(a.Value, b.Value)
	})
	dummy := &ListNode{}
	p := dummy
	for _, e := range tmp {
		p.Next = e.Node
		p = p.Next
	}
	p.Next = nil // 记得断掉最后一个节点的 Next, 置为 nil, 否则检测程序在遍历的时候会出错,
	return dummy.Next
}
