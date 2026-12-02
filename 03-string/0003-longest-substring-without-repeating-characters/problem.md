# 3. 无重复字符的最长子串 / Longest Substring Without Repeating Characters

- 难度：中等
- 标签：哈希表、字符串、滑动窗口
- 相关题型（本次筛选）：哈希表、字符串
- 官方学习计划专题：滑动窗口
- 本仓库归入：`03-string`（字符串）
- 链接：https://leetcode.cn/problems/longest-substring-without-repeating-characters/


## 题意（简述）

给一个字符串，找出其中不含重复字符的最长连续子串，返回它的长度。

> 这里只写自己的简短题意，做题时请以力扣原题为准：https://leetcode.cn/problems/longest-substring-without-repeating-characters/

## 怎么练

1. 先自己想思路，再在 `solution.go` 里按函数签名实现。函数目前返回零值，留了 TODO。
2. 实现后，去掉 `solution_test.go` 里每条测试开头的 `t.Skip(...)`。
3. 在本仓库根目录运行：

```bash
go test ./...
```

只跑这一题：

```bash
go test ./03-string/0003-longest-substring-without-repeating-characters
```

4. 华为机考一般要自己处理标准输入 / 标准输出，不要只满足力扣函数签名。可参考仓库里的 `cmd/stdio-template`。

## 思路位

滑动窗口：右端扩张，左端在遇到重复字符时收缩；用哈希表记下字符最近出现的位置。

（一起做题时再把完整思路和注意点写在这里。）
