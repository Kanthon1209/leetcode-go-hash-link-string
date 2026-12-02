package p0079

import "testing"

func TestExist(t *testing.T) {
	t.Skip("实现 Exist 后去掉本行，再运行 go test")

	board := [][]byte{
		{'A', 'B', 'C', 'E'},
		{'S', 'F', 'C', 'S'},
		{'A', 'D', 'E', 'E'},
	}
	if !Exist(board, "ABCCED") {
		t.Errorf("ABCCED 应为 true")
	}
	if !Exist(board, "SEE") {
		t.Errorf("SEE 应为 true")
	}
	if Exist(board, "ABCB") {
		t.Errorf("ABCB 应为 false")
	}
}
