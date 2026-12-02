package p0146

type LRUCache struct {
	capacity int
	length   int
	mp       map[int]*BiNode
	head     *BiNode
	tail     *BiNode
}

type BiNode struct {
	Key  int
	Val  int
	Prev *BiNode
	Next *BiNode
}

func Constructor(capacity int) LRUCache {
	dummyHead := &BiNode{}
	dummyTail := &BiNode{}
	dummyHead.Next = dummyTail
	dummyTail.Prev = dummyHead
	return LRUCache{
		capacity: capacity,
		mp:       make(map[int]*BiNode, capacity),
		head:     dummyHead,
		tail:     dummyTail,
	}
}

func (this *LRUCache) Get(key int) int {
	if node, ok := this.mp[key]; ok {
		if node.Prev == this.head {
			return node.Val // 如果是头部, 直接返回
		}
		rs := node.Val
		// 将节点移除, 放到头部
		node.Prev.Next = node.Next
		node.Next.Prev = node.Prev

		node.Next = this.head.Next
		this.head.Next.Prev = node

		node.Prev = this.head
		this.head.Next = node
		return rs
	} else {
		return -1
	}
}

func (this *LRUCache) Put(key int, value int) {
	// 先判断命中与否
	if node, ok := this.mp[key]; ok {
		// 如果命中, 那么更新数值, 更新节点位置
		// 如果在 hashmap 中, 那么将 node.Val 更新, 并将 节点放到第一个位置
		node.Val = value //
		if node.Prev == this.head {
			// 判断, 如果已经在头部了, 那么就不移动了
			return
		}
		// 将节点移除, 放到头部
		node.Prev.Next = node.Next
		node.Next.Prev = node.Prev

		node.Next = this.head.Next
		this.head.Next.Prev = node

		node.Prev = this.head
		this.head.Next = node

	} else { // 没有命中, 要看当前 size
		if this.length < this.capacity {
			//
			this.length += 1 // 将长度++
		} else { //
			// 超过 capacity 1. 从hashmap中删除最后一个节点 2. 从双向链表中删除最后一个节点
			keyToDelete := this.tail.Prev.Key
			this.tail.Prev = this.tail.Prev.Prev
			this.tail.Prev.Next = this.tail
			delete(this.mp, keyToDelete)
			// 并把新的节点放进来
		}
		// 总之是要构造节点放到第一个位置的
		node := &BiNode{ // 构造好对应的节点放到首个位置
			Key:  key,
			Val:  value,
			Prev: this.head,
			Next: this.head.Next,
		}
		this.head.Next.Prev = node
		this.head.Next = node
		this.mp[key] = node // 将 hashmap 放上键值对
	}
}

/**
 * Your LRUCache object will be instantiated and called as such:
 * obj := Constructor(capacity);
 * param_1 := obj.Get(key);
 * obj.Put(key,value);
 */
