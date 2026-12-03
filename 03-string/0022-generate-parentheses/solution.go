package p0022

// GenerateParenthesis 生成 n 对括号的所有合法组合。
func GenerateParenthesis(n int) []string {
	var dfs func()
	left, right := 0, 0
	ans := []string{}
	builder := []byte{}
	dfs = func() {
		if left < right || left > n || right > n {
			return // 左括号数量总是应该少于右括号数量, 这个链路废掉
		}
		if left+right == 2*n && left == right {
			ans = append(ans, string(builder))
			return
		}

		builder = append(builder, '(')
		left += 1
		dfs()
		left -= 1
		builder = builder[:len(builder)-1]

		builder = append(builder, ')')
		right += 1
		dfs()
		right -= 1
		builder = builder[:len(builder)-1]
	}
	dfs()
	return ans
}
