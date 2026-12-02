# 208. 实现 Trie (前缀树) / Implement Trie (Prefix Tree)

- 难度：中等
- 标签：设计、Trie（前缀树）、哈希表、字符串
- 相关题型（本次筛选）：哈希表、字符串
- 官方学习计划专题：图论
- 本仓库归入：`03-string`（字符串）
- 链接：https://leetcode.cn/problems/implement-trie-prefix-tree/

- 归类说明：官方归在「图论」专题；Trie 是字符串常用结构，归入 03-string。

## 题意（简述）

实现一棵前缀树：支持插入一个单词、查询某个完整单词是否出现过、查询是否有单词以某个前缀开头。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/implement-trie-prefix-tree/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./03-string/0208-implement-trie-prefix-tree
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

每个节点用数组或哈希表挂 26 个小写字母孩子，并用标记表示是否有单词在此结束。

（一起做题时再把完整思路和注意点写在这里。）
