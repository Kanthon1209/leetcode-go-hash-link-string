# 438. 找到字符串中所有字母异位词 / Find All Anagrams in a String

- 难度：中等
- 标签：哈希表、字符串、滑动窗口
- 相关题型（本次筛选）：哈希表、字符串
- 官方学习计划专题：滑动窗口
- 本仓库归入：`03-string`（字符串）
- 链接：https://leetcode.cn/problems/find-all-anagrams-in-a-string/


## 题意（简述）

在字符串 s 中找出所有与字符串 p 互为字母异位词的子串，返回这些子串的起始下标（顺序不限）。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/find-all-anagrams-in-a-string/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./03-string/0438-find-all-anagrams-in-a-string
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

固定窗口长度等于 p，用计数比较两个词的字母频次是否相同。

（一起做题时再把完整思路和注意点写在这里。）
