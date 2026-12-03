package p0072

// MinDistance 返回将 word1 变成 word2 的最少编辑次数。
func MinDistance(word1 string, word2 string) int {
	// 有点难
	// 有点难想

	dp := make([][]int, len(word1)+1) //
	for i := 0; i < len(dp); i++ {
		dp[i] = make([]int, len(word2)+1)
	}
	for i := 0; i < len(word1)+1; i++ {
		dp[i][0] = i
	}
	for j := 0; j < len(word2)+1; j++ {
		dp[0][j] = j
	}
	for i := 1; i < len(word1)+1; i++ {
		for j := 1; j < len(word2)+1; j++ {
			if word1[i-1] == word2[j-1] {
				dp[i][j] = dp[i-1][j-1]
			} else {
				dp[i][j] = min(dp[i-1][j]+1, dp[i][j-1]+1, dp[i-1][j-1]+1)
			}
		}
	}
	return dp[len(word1)][len(word2)] // 其实长度就是最后一个元素, 对应索引位置是 len(word1) + 1
}
