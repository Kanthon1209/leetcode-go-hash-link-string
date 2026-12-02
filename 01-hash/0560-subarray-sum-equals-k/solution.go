package p0560

// SubarraySum 返回连续子数组和等于 k 的个数。
func SubarraySum(nums []int, k int) int {
	prefix := 0
	count := 0 // 用以统计 和为 k 的子数组的个数
	mp := make(map[int]int, len(nums))
	mp[0] = 1 // 表示的是prefix[0]
	// 我们知道 prefix[j] - prefix[i] = sum[i, j]
	for i := 0; i < len(nums); i++ {
		prefix += nums[i]
		count += mp[prefix-k]
		mp[prefix]++
	}
	return count
}
