# 142. 环形链表 II / Linked List Cycle II

- 难度：中等
- 标签：哈希表、链表、双指针、Floyd 判圈算法
- 相关题型（本次筛选）：哈希表、链表
- 官方学习计划专题：链表
- 本仓库归入：`02-linked-list`（链表）
- 链接：https://leetcode.cn/problems/linked-list-cycle-ii/


## 题意（简述）

判断链表是否有环。若有环，返回环的入口节点；若无环，返回空。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/linked-list-cycle-ii/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./02-linked-list/0142-linked-list-cycle-ii
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

哈希表记下走过的节点即可；也可以用快慢指针，相遇后再把一个指针回到头一起走。

（一起做题时再把完整思路和注意点写在这里。）
