package p0105

// TreeNode 与力扣定义一致。
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// BuildTree 根据前序、中序遍历还原二叉树。
/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func BuildTree(preorder []int, inorder []int) *TreeNode {
	preIdx := 0
	mp := make(map[int]int, len(inorder))
	for idx, item := range inorder {
		mp[item] = idx
	}
	var build func(left, right int) *TreeNode // 为什么要先声明后赋值, 因为 build 函数中用到了自己
	// 匿名函数作用域内引用自己过不了编译器
	// 另外是, 我们希望用闭包, 不希望每次传递完整参数, 所以放到这里, 作用域
	build = func(left, right int) *TreeNode {
		if left > right {
			return nil
		}
		rootVal := preorder[preIdx]
		mid := mp[rootVal]
		preIdx++

		return &TreeNode{
			Val:   rootVal,
			Left:  build(left, mid-1),
			Right: build(mid+1, right),
		}
	}
	return build(0, len(preorder)-1)

}
