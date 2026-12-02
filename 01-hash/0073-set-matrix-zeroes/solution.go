package p0073

// SetZeroes 若 matrix[i][j] == 0，则把第 i 行和第 j 列全部置零。原地修改。
func SetZeroes(matrix [][]int) {
	m, n := len(matrix), len(matrix[0])
	// 传入进来的是 slice, 那么我们对 slice 进行修改外面的 slice 会直接改变, 因为 slice 中存有指针
	firstRowZero, firstColZero := false, false
	for i := 0; i < n; i++ {
		if matrix[0][i] == 0 {
			firstRowZero = true
		}
	}
	for i := 0; i < m; i++ {
		if matrix[i][0] == 0 {
			firstColZero = true
		}
	}

	for r := 1; r < m; r++ {
		for c := 1; c < n; c++ {
			if matrix[r][c] == 0 {
				matrix[0][c] = 0
				matrix[r][0] = 0
			}
		}

	}
	for i := 1; i < m; i++ {
		for j := 1; j < n; j++ {
			if matrix[i][0] == 0 || matrix[0][j] == 0 {
				matrix[i][j] = 0
			}
		}
	}
	if firstRowZero {
		for i := range n {
			matrix[0][i] = 0
		}
	}
	if firstColZero {
		for i := range m {
			matrix[i][0] = 0
		}
	}
}
