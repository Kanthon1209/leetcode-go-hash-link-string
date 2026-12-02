package p0002

// ListNode 与力扣定义一致。
type ListNode struct {
	Val  int
	Next *ListNode
}

// AddTwoNumbers 将两个逆序存放的非负整数相加，返回同样形式的和。
func AddTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	// TODO: 一起做这题时再实现
	dummy := ListNode{}
	tail := &dummy
	carry := 0
	for l1 != nil || l2 != nil || carry != 0 {
		sum := carry
		if l1 != nil {
			sum += l1.Val
			l1 = l1.Next
		}
		if l2 != nil {
			sum += l2.Val
			l2 = l2.Next
		}
		carry = sum / 10
		tail.Next = &ListNode{
			Val:  sum % 10,
			Next: nil,
		}
		tail = tail.Next
	}
	return dummy.Next
}
