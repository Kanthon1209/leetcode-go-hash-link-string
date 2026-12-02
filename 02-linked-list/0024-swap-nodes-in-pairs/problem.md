# 24. 两两交换链表中的节点 / Swap Nodes in Pairs

- 难度：中等
- 标签：递归、链表
- 相关题型（本次筛选）：链表
- 官方学习计划专题：链表
- 本仓库归入：`02-linked-list`（链表）
- 链接：https://leetcode.cn/problems/swap-nodes-in-pairs/


## 题意（简述）

将链表中的节点每两个一组交换位置，返回新的头节点。要求真正交换节点，而不是只改节点里的值。如果最后剩一个节点，保持不动。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/swap-nodes-in-pairs/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./02-linked-list/0024-swap-nodes-in-pairs
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

迭代时用哑节点更稳；也可以递归：交换前两个，再接上后面已经交换好的子链表。

（一起做题时再把完整思路和注意点写在这里。）
