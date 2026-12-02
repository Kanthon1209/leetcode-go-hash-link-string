package p0114

import (
	"reflect"
	"testing"
)

func TestFlatten(t *testing.T) {

	root := &TreeNode{
		Val: 1,
		Left: &TreeNode{
			Val:   2,
			Left:  &TreeNode{Val: 3},
			Right: &TreeNode{Val: 4},
		},
		Right: &TreeNode{
			Val:   5,
			Right: &TreeNode{Val: 6},
		},
	}
	Flatten(root)

	var got []int
	for n := root; n != nil; n = n.Right {
		if n.Left != nil {
			t.Fatalf("展开后左指针应为空，节点 %d 的 Left 非空", n.Val)
		}
		got = append(got, n.Val)
	}
	want := []int{1, 2, 3, 4, 5, 6}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
