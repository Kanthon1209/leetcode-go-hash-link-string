package p0347

import "container/heap"

type Entry struct {
	Num   int
	Count int
}

type Heap []Entry

func (heap Heap) Len() int {
	return len(heap)
}

func (heap Heap) Less(i, j int) bool {
	return heap[i].Count < heap[j].Count
}

func (heap Heap) Swap(i, j int) {
	heap[i], heap[j] = heap[j], heap[i]
}

func (heap *Heap) Pop() any {
	old := *heap // old 是 heap slice, 就是这个 slice
	n := len(old)
	*heap = old[:n-1] // 这里是在这个 slice 基础之上创建了一个新的 slice
	// 并赋值给 *heap 指针指向的位置
	return old[n-1]
}

func (heap *Heap) Push(x any) {
	*heap = append(*heap, x.(Entry))
}

// TopKFrequent 返回数组中出现频率最高的 k 个元素，顺序不限。
func TopKFrequent(nums []int, k int) []int {
	h := &Heap{}
	heap.Init(h)
	counts := make(map[int]int, len(nums))
	for _, num := range nums {
		counts[num] += 1
	}
	for num, count := range counts {
		e := Entry{num, count}
		if h.Len() < k {
			// 没有放满 k 个元素的时候只管往里面 Push
			heap.Push(h, e)
		} else {
			// 放满了 K 的时候要注意
			if e.Count > (*h)[0].Count {
				// 当前元素比堆顶元素要大, 那么堆顶元素, 你不够大
				// 你该滚出当前堆了, 小根堆堆顶元素随时等待被淘汰的
				heap.Pop(h)
				heap.Push(h, e)
			}
		}
	}
	ans := []int{}
	for h.Len() > 0 {
		ans = append(ans, heap.Pop(h).(Entry).Num)
	}
	return ans
}
