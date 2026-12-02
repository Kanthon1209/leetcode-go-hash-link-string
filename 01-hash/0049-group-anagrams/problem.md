# 49. 字母异位词分组 / Group Anagrams

- 难度：中等
- 标签：数组、哈希表、字符串、排序
- 相关题型（本次筛选）：哈希表、字符串
- 官方学习计划专题：哈希
- 本仓库归入：`01-hash`（哈希表）
- 链接：https://leetcode.cn/problems/group-anagrams/


## 题意（简述）

给定一组字符串，把互为字母异位词的分到同一组。字母异位词是指字母种类和出现次数都相同、次序可以不同的词。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/group-anagrams/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./01-hash/0049-group-anagrams
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

常见做法是用排序后的串，或字母计数作为哈希键。

（一起做题时再把完整思路和注意点写在这里。）
