# 148. 排序链表 / Sort List

- 难度：中等
- 标签：链表、双指针、分治、排序、归并排序
- 相关题型（本次筛选）：链表
- 官方学习计划专题：链表
- 本仓库归入：`02-linked-list`（链表）
- 链接：https://leetcode.cn/problems/sort-list/


## 题意（简述）

对链表中的节点按值升序排序，返回新的头节点。题目希望做到 O(n log n) 时间，并尽量只用常数级额外空间。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/sort-list/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./02-linked-list/0148-sort-list
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

链表归并排序：快慢指针找中点、断开、递归排序再合并。

（一起做题时再把完整思路和注意点写在这里。）
