package p0138

// Node 带随机指针的链表节点，与力扣定义一致。
type Node struct {
	Val    int
	Next   *Node
	Random *Node
}

// CopyRandomList 深拷贝带随机指针的链表。
func CopyRandomList(head *Node) *Node {
	// TODO: 一起做这题时再实现
	_ = head
	return nil
}
