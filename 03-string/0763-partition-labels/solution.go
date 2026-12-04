package p0763

// PartitionLabels 返回划分片段后每段的长度。
func PartitionLabels(s string) []int {
	// 我来想想,找到每一个字母的第一次出现位置和最后一次出现位置, 然后合并

	last := [26]int{}
	for i := range s {
		last[s[i]-'a'] = i // 如果没有的话会自动创建这个 Entrys
		// 如果有的话
	}
	ans := make([]int, 0, len(s))
	l, r := 0, 0
	for i := 0; i < len(s); i++ {
		// 我们逐个进行检查, 判断左右边界
		r = max(r, last[s[i]-'a']) // 更新右边界
		if i == r {
			ans = append(ans, r-l+1)
			l = r + 1
		}
	}
	return ans
}
