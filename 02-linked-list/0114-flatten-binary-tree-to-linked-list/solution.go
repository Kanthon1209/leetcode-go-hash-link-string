package p0114

// TreeNode 与力扣定义一致。
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// Flatten 将二叉树原地展开为先序顺序的单链表（右指针当 next）。
func Flatten(root *TreeNode) {
	dummy := &TreeNode{}
	tail := dummy
	var preorder func(node *TreeNode)
	preorder = func(node *TreeNode) {
		if node == nil {
			return
		}
		// 这里有个坑, 应该先把当前节点的左右节点保存, 再进行递归
		// 因为递归进去的时候会把 tail 节点的左右节点改掉, 出来如果进行下一次 preorder 函数的时候会进入错误的节点
		LeftNode, RightNode := node.Left, node.Right // 所以这里先保存一下
		tail.Right = node
		tail.Left = nil
		tail = tail.Right
		//
		preorder(LeftNode)
		preorder(RightNode)
	}
	preorder(root)
}
