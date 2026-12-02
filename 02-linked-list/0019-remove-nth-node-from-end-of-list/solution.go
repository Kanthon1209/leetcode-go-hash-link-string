package p0019

// ListNode 与力扣定义一致。
type ListNode struct {
	Val  int
	Next *ListNode
}

// RemoveNthFromEnd 删除链表的倒数第 n 个节点，返回新的头节点。
func RemoveNthFromEnd(head *ListNode, n int) *ListNode {
	// TODO: 一起做这题时再实现
	slow, fast := head, head
	for i := 0; i < n+1; i++ {
		if fast == nil {
			return head.Next
		}
		fast = fast.Next
	}
	for fast != nil {
		slow = slow.Next
		fast = fast.Next
	}
	slow.Next = slow.Next.Next
	return head
}
