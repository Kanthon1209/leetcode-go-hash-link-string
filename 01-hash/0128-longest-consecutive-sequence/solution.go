package p0128

// LongestConsecutive 返回未排序数组中最长连续序列的长度。
func LongestConsecutive(nums []int) int {
	mp := make(map[int]bool, len(nums)) // 给一个 hint, 防止频繁的扩容, rehash
	for _, num := range nums {
		mp[num] = true // 可以直接赋值, 如果没有的话会直接创建, 有的话会直接覆盖
	}
	maxLen := 0
	for num := range mp {
		if _, ok := mp[num-1]; ok {
			// 如果前一个在 hashmap 中, 那么不进行遍历
			continue
		} else {
			tmp_len := 1
			for i := num + 1; ; i++ {
				if _, ok := mp[i]; ok {
					tmp_len++
				} else {
					break
				}
			}
			maxLen = max(maxLen, tmp_len)
		}
	}
	return maxLen
}
