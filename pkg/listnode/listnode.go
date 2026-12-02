package listnode

// ListNode 与力扣 Go 题解中的链表节点一致。
type ListNode struct {
	Val  int
	Next *ListNode
}

// FromSlice 用切片顺序建一条单向链表，空切片返回 nil。
func FromSlice(vals []int) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for _, v := range vals {
		cur.Next = &ListNode{Val: v}
		cur = cur.Next
	}
	return dummy.Next
}

// ToSlice 把链表值按顺序收成切片。环会导致死循环，测有环题请不要调用它。
func ToSlice(head *ListNode) []int {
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

// FromSliceWithCycle 建一条链表，pos 为环入口下标（从 0 起）；pos < 0 表示无环。
func FromSliceWithCycle(vals []int, pos int) *ListNode {
	head := FromSlice(vals)
	if pos < 0 || head == nil {
		return head
	}
	var tail, entry *ListNode
	i := 0
	for cur := head; cur != nil; cur = cur.Next {
		if i == pos {
			entry = cur
		}
		tail = cur
		i++
	}
	if tail != nil && entry != nil {
		tail.Next = entry
	}
	return head
}
