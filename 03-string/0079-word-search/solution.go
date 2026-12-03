package p0079

// Exist 判断矩阵中是否存在走出 word 的相邻路径。
func Exist(board [][]byte, word string) bool {
	if len(board) == 0 {
		return false
	}
	if len(board[0]) == 0 {
		return false
	}
	m, n := len(board), len(board[0])
	visited := make([][]bool, m)
	// 全都初始化为 false
	for i := 0; i < m; i++ {
		visited[i] = make([]bool, n)
	}
	var dfs func(idx, i, j int) bool
	dfs = func(idx, i, j int) bool {

		// 先看越界
		if i < 0 || i >= m || j < 0 || j >= n {
			return false
		}
		// 不越界再看, 看一下访问过没有, 不要重复访问
		if visited[i][j] {
			return false
		}
		// 不越界, 没有访问过, 再判断一样不
		if board[i][j] != word[idx] {
			return false
		}

		visited[i][j] = true
		defer func() {
			visited[i][j] = false
		}()
		if idx == len(word)-1 {
			// 能走到这个位置, 说明已经
			// 如果到达了单词的最后一个位置, 说明符合了
			return true
		}
		// 到这里, 说明没有到最后一个位置, 还要往深层继续
		// 符合, 但是还没有到达最后一层
		// 短路或, 只要有一个 true, 那么就直接返回了
		// 退出来的时候要把 visited 置 false
		return dfs(idx+1, i-1, j) || dfs(idx+1, i+1, j) || dfs(idx+1, i, j-1) || dfs(idx+1, i, j+1)

	}
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if dfs(0, i, j) {
				return true
			} else {
				for i := 0; i < m; i++ {
					clear(visited[i]) //
				}
			}
		}
	}
	return false
}
