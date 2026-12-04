package p0139

// WordBreak 判断 s 能否由 wordDict 中的单词拼接而成。
func WordBreak(s string, wordDict []string) bool {
	// 感觉是 动态规划
	dp := make([]bool, len(s)+1) // 全都是 false
	dp[0] = true
	for i := 0; i <= len(s); i++ {
		for _, word := range wordDict {
			if i >= len(word) && dp[i-len(word)] && word == s[i-len(word):i] {
				dp[i] = true
			}
		}
	}
	return dp[len(s)]
}
