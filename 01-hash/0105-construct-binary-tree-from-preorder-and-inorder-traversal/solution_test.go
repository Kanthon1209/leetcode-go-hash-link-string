package p0105

import "testing"

func TestBuildTree(t *testing.T) {
	t.Skip("实现 BuildTree 后去掉本行，再运行 go test")

	root := BuildTree([]int{3, 9, 20, 15, 7}, []int{9, 3, 15, 20, 7})
	if root == nil || root.Val != 3 {
		t.Fatalf("根应为 3，得到 %#v", root)
	}
	if root.Left == nil || root.Left.Val != 9 {
		t.Fatalf("左孩子应为 9")
	}
	if root.Right == nil || root.Right.Val != 20 {
		t.Fatalf("右孩子应为 20")
	}
}
