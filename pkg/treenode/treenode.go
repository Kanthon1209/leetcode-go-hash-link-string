package treenode

// TreeNode 与力扣 Go 题解中的二叉树节点一致。
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// FromLevelOrder 用层序切片建树，nil 表示空孩子。
// 例：[]*int{p(1), p(2), p(3), nil, p(4)} 。
func FromLevelOrder(vals []*int) *TreeNode {
	if len(vals) == 0 || vals[0] == nil {
		return nil
	}
	root := &TreeNode{Val: *vals[0]}
	q := []*TreeNode{root}
	i := 1
	for len(q) > 0 && i < len(vals) {
		node := q[0]
		q = q[1:]
		if i < len(vals) && vals[i] != nil {
			node.Left = &TreeNode{Val: *vals[i]}
			q = append(q, node.Left)
		}
		i++
		if i < len(vals) && vals[i] != nil {
			node.Right = &TreeNode{Val: *vals[i]}
			q = append(q, node.Right)
		}
		i++
	}
	return root
}

// Int 方便在测试里写层序数据。
func Int(v int) *int { return &v }
