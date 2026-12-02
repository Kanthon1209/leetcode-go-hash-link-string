# 105. 从前序与中序遍历序列构造二叉树 / Construct Binary Tree from Preorder and Inorder Traversal

- 难度：中等
- 标签：树、数组、哈希表、分治、二叉树
- 相关题型（本次筛选）：哈希表
- 官方学习计划专题：二叉树
- 本仓库归入：`01-hash`（哈希表）
- 链接：https://leetcode.cn/problems/construct-binary-tree-from-preorder-and-inorder-traversal/

- 归类说明：官方归在「二叉树」专题，因标签含哈希表收入主清单；时间紧可后置。哈希表用来加速中序下标查找。

## 题意（简述）

已知一棵二叉树的前序遍历和中序遍历（节点值互不相同），还原这棵树并返回根节点。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/construct-binary-tree-from-preorder-and-inorder-traversal/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./01-hash/0105-construct-binary-tree-from-preorder-and-inorder-traversal
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

前序第一个值是根；用哈希表记下中序值到下标，以便切出左右子树区间。

（一起做题时再把完整思路和注意点写在这里。）
