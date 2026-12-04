package p0438

// FindAnagrams 返回 s 中所有与 p 互为异位词的子串起始下标。
func FindAnagrams(s string, p string) []int {
	m, n := len(s), len(p)
	if m < n {
		return nil
	}
	cur := [256]int{}
	pattern := [256]int{}
	for i := range p {
		cur[s[i]] += 1
		pattern[p[i]] += 1 // byte 类型可以直接作为索引
	}
	ans := make([]int, 0, len(s)-len(p)+1)
	if cur == pattern {
		ans = append(ans, 0)
	}
	for i := len(p); i < len(s); i++ {
		cur[s[i-len(p)]]--
		cur[s[i]]++
		if cur == pattern {
			ans = append(ans, i-len(p)+1)
		}
	}
	return ans
}
