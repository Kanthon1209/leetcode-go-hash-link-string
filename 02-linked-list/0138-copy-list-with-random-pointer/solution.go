package p0138

// Node 带随机指针的链表节点，与力扣定义一致。
type Node struct {
	Val    int
	Next   *Node
	Random *Node
}

// CopyRandomList 深拷贝带随机指针的链表。
func CopyRandomList(head *Node) *Node {
	mp := make(map[*Node]*Node)
	for cur := head; cur != nil; cur = cur.Next {
		mp[cur] = &Node{
			Val: cur.Val,
		}
	}
	for cur := head; cur != nil; cur = cur.Next {
		mp[cur].Next = mp[cur.Next]
		mp[cur].Random = mp[cur.Random]
	}
	return mp[head]
}
