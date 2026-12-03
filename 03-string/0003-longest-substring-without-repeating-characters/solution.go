package p0003

// LengthOfLongestSubstring 返回不含重复字符的最长子串长度。
func LengthOfLongestSubstring(s string) int {
	l, r := 0, 0
	maxLen := 0
	mp := make(map[byte]int) // 存放一个元素上次出现的位置
	for r = 0; r < len(s); r++ {
		// 注意这里的 len(s) 应该是字节数量
		if lastIdx, ok := mp[s[r]]; ok {
			// 如果右指针指向的元素已经出现在 hashmap 中
			// 且位置要在窗口内
			if l <= lastIdx {
				l = lastIdx + 1
			}
			// 不管位置在不在窗口内, 都要去更新该字符最后出现位置
			mp[s[r]] = r
		} else {
			// 说明新的不在
			mp[s[r]] = r
		}
		maxLen = max(maxLen, r-l+1)
	}
	return maxLen
}
