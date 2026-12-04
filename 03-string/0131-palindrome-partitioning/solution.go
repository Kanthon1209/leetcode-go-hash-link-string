package p0131

import "slices"

// Partition 返回将 s 分割成回文子串的所有方案。
func Partition(s string) [][]string {
	m := len(s)
	isPalin := make([][]bool, m)
	for i := range isPalin {
		isPalin[i] = make([]bool, m)
	}
	for length := 1; length <= m; length++ {
		for i := 0; i <= m-length; i++ {
			if s[i] == s[i+length-1] && (length <= 2 || isPalin[i+1][i+length-2]) {
				isPalin[i][i+length-1] = true
			}
		}
	}

	ans := [][]string{}
	tmp := []string{}
	var dfs func(start int)
	dfs = func(start int) {
		if start == m {
			ans = append(ans, slices.Clone(tmp))
			return
		}
		for i := start; i < m; i++ {
			if isPalin[start][i] {
				tmp = append(tmp, s[start:i+1])
				dfs(i + 1)
				tmp = tmp[:len(tmp)-1]
			}
		}
	}
	dfs(0)
	return ans
}
