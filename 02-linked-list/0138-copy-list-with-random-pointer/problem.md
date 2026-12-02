# 138. 随机链表的复制 / Copy List with Random Pointer

- 难度：中等
- 标签：哈希表、链表
- 相关题型（本次筛选）：哈希表、链表
- 官方学习计划专题：链表
- 本仓库归入：`02-linked-list`（链表）
- 链接：https://leetcode.cn/problems/copy-list-with-random-pointer/


## 题意（简述）

深拷贝一条特殊链表：每个节点除了 next，还有一个 random，可能指向任意节点或为空。拷贝后的链表不能与原链表共享节点。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/copy-list-with-random-pointer/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./02-linked-list/0138-copy-list-with-random-pointer
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

用哈希表记下「原节点 -> 拷贝节点」，再分别接好 next 和 random；也可以先把拷贝节点插在原节点后面再拆开。

（一起做题时再把完整思路和注意点写在这里。）
