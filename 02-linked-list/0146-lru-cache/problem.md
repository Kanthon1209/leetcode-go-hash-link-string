# 146. LRU 缓存 / LRU Cache

- 难度：中等
- 标签：设计、哈希表、链表、双向链表
- 相关题型（本次筛选）：哈希表、链表
- 官方学习计划专题：链表
- 本仓库归入：`02-linked-list`（链表）
- 链接：https://leetcode.cn/problems/lru-cache/


## 题意（简述）

实现一个固定容量的 LRU 缓存。Get 和 Put 都要尽量做到平均 O(1)。容量满时再放入新键，应淘汰最近最久未被使用的键。访问（Get 成功或 Put 更新）会让这个键变成最近使用。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/lru-cache/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./02-linked-list/0146-lru-cache
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

哈希表定位节点，双向链表维护使用顺序，是最典型的实现。

（一起做题时再把完整思路和注意点写在这里。）
