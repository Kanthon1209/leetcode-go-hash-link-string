package p0051

// SolveNQueens 返回 n 皇后问题的所有不同解。
func SolveNQueens(n int) [][]string {
	if n <= 0 {
		return nil
	}
	board := make([][]byte, n)
	for i := range board {
		board[i] = make([]byte, n)
		for idx := range board[i] {
			board[i][idx] = '.'
		}
	}
	col := make([]bool, n)
	main := make([]bool, 2*n-1)
	anti := make([]bool, 2*n-1)
	ans := [][]string{}
	var dfs func(i int)
	dfs = func(i int) {
		if i == n {
			tmp := []string{}
			for _, line := range board {
				tmp = append(tmp, string(line))
			}
			ans = append(ans, tmp)
		}
		for j := range n {
			// 如果 i, j 这个格子不行, 直接跳过, 如果行, 那么设置 row, col, main, anti 占用
			if col[j] || main[j-i+n-1] || anti[i+j] {
				// 有冲突
			} else {
				// 到这里肯定全 false
				col[j], main[j-i+n-1], anti[i+j] = true, true, true
				board[i][j] = 'Q'
				dfs(i + 1)
				board[i][j] = '.'
				col[j], main[j-i+n-1], anti[i+j] = false, false, false
			}
		}
	}

	dfs(0)
	return ans
}
