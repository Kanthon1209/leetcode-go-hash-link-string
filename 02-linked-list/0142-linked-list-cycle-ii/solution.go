package p0142

// ListNode 与力扣定义一致。
type ListNode struct {
	Val  int
	Next *ListNode
}

// DetectCycle 若有环则返回入口节点，否则返回 nil。
func DetectCycle(head *ListNode) *ListNode {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
		if slow == fast {
			p := head
			for p != slow {
				p = p.Next
				slow = slow.Next
			}
			return p
		}
	}
	return nil
}
