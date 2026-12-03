package p0005

// LongestPalindrome 返回 s 中的一个最长回文子串。
func LongestPalindrome(s string) string {
	var ans string
	maxLen := 0
	expand := func(left, right int) {
		for left >= 0 && right < len(s) && s[left] == s[right] {
			left--
			right++
		}
		if right-left-1 > maxLen {
			maxLen = right - left - 1
			ans = s[left+1 : right]
		}
	}
	for i := 0; i < len(s); i++ {
		expand(i, i) // 奇数
		expand(i, i+1)
	}
	return ans
}
