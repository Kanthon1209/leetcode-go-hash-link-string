package p0024

// ListNode 与力扣定义一致。
type ListNode struct {
	Val  int
	Next *ListNode
}

// SwapPairs 两两交换相邻节点，返回新的头节点。
func SwapPairs(head *ListNode) *ListNode {
	dummy := &ListNode{}
	dummy.Next = head
	l := dummy
	for l.Next != nil && l.Next.Next != nil {
		p, r := l.Next, l.Next.Next
		// 交换
		l.Next = r
		p.Next = r.Next
		r.Next = p
		l = l.Next.Next
	}
	return dummy.Next
}
