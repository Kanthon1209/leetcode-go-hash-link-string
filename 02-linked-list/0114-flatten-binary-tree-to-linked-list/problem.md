# 114. 二叉树展开为链表 / Flatten Binary Tree to Linked List

- 难度：中等
- 标签：栈、树、深度优先搜索、链表、二叉树
- 相关题型（本次筛选）：链表
- 官方学习计划专题：二叉树
- 本仓库归入：`02-linked-list`（链表）
- 链接：https://leetcode.cn/problems/flatten-binary-tree-to-linked-list/

- 归类说明：官方归在「二叉树」专题，因标签含链表收入主清单；展开后用右指针充当 next。时间紧可后置。

## 题意（简述）

把二叉树原地展开成一条单链表：展开次序与先序遍历相同，用每个节点的右指针指向下一个节点，左指针置空。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/flatten-binary-tree-to-linked-list/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./02-linked-list/0114-flatten-binary-tree-to-linked-list
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

可以先递归展开左右子树，再把左子树接到右边、原右子树接到末尾；也可以用先序记录再串起来。

（一起做题时再把完整思路和注意点写在这里。）
